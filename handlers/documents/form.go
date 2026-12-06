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

// save creates any new tag names on first use, so writers can add their own.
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

		ids := []int64{}
		for _, name := range f.Tags {
			name = strings.ToLower(strings.TrimSpace(name))
			tag, _, err := model.FirstOrCreate[models.Tag](ctx, db.Values{"name": name}, nil)
			if err != nil {
				return err
			}
			if !slices.Contains(ids, tag.ID) {
				ids = append(ids, tag.ID)
			}
		}

		_, err := model.Sync(ctx, document, "tags", ids)

		return err
	})
}
