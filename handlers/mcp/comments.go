package mcp

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

type newComment struct {
	DocumentID int64  `json:"document_id"`
	Body       string `json:"body" jsonschema:"Markdown"`
	ParentID   *int64 `json:"parent_id,omitempty" jsonschema:"the comment to reply to, on the same document"`
}

var addComment = newTool(models.CommentsCreate, "add_comment",
	"Comment on a document, or reply to one of its comments.",
	func(ctx context.Context, in newComment) (any, error) {
		document, err := models.FindDocument(ctx, in.DocumentID)
		if err != nil {
			return nil, err
		}

		draft := actions.CommentDraft{Body: in.Body, ParentID: in.ParentID}
		if err := validate(ctx, &draft); err != nil {
			return nil, err
		}

		return actions.PostComment(ctx, &document, models.CurrentUser(ctx).ID, draft)
	})

type commentEdit struct {
	CommentID int64  `json:"comment_id"`
	Body      string `json:"body" jsonschema:"Markdown"`
}

var editComment = newTool(models.CommentsUpdate, "edit_comment",
	"Rewrite one of your own comments. It shows as edited.",
	func(ctx context.Context, in commentEdit) (any, error) {
		comment, err := model.Find[models.Comment](ctx, in.CommentID)
		if err != nil {
			return nil, err
		}

		if err := auth.Authorize(ctx, models.UpdateComment(&comment)); err != nil {
			return nil, err
		}

		draft := actions.CommentDraft{Body: in.Body}
		if err := validate(ctx, &draft); err != nil {
			return nil, err
		}

		return comment, actions.EditComment(ctx, &comment, draft.Body)
	})

type commentRef struct {
	CommentID int64 `json:"comment_id"`
}

var deleteComment = newTool(models.CommentsDelete, "delete_comment",
	"Delete a comment. Its replies stay, under a [deleted] placeholder.",
	func(ctx context.Context, in commentRef) (any, error) {
		comment, err := model.Find[models.Comment](ctx, in.CommentID)
		if err != nil {
			return nil, err
		}

		if err := auth.Authorize(ctx, models.DeleteComment()); err != nil {
			return nil, err
		}

		return map[string]bool{"deleted": true}, actions.DeleteComment(ctx, &comment)
	})
