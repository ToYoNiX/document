package documents

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type Form struct {
	Title string   `json:"title"`
	Body  string   `json:"body"`
	Tags  []string `json:"tags"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
		rule.Field(&f.Tags, rule.Max(10), rule.Each(rule.Required, rule.Max(50))),
	)
}

// save writes the document and replaces its tags in one transaction. Tag names
// are normalised and created on first use, so writers can add new ones.
func (f *Form) save(ctx context.Context, document *models.Document) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		document.Title, document.Body = f.Title, f.Body

		write := model.Save[models.Document]
		if document.ID == 0 {
			write = model.Create[models.Document]
		}
		if err := write(ctx, document); err != nil {
			return err
		}

		ids := make([]int64, 0, len(f.Tags))
		for _, name := range tagNames(f.Tags) {
			tag, _, err := model.FirstOrCreate[models.Tag](ctx, db.Values{"name": name}, nil)
			if err != nil {
				return err
			}
			ids = append(ids, tag.ID)
		}

		_, err := model.Sync(ctx, document, "tags", ids)

		return err
	})
}

func tagNames(raw []string) []string {
	var names []string
	for _, tag := range raw {
		name := strings.ToLower(strings.TrimSpace(tag))
		if name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}

	return names
}
