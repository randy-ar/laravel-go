package posts

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Datatypes
type NewPost struct {
	Title  string  `json:"title"`
	Body   *string `json:"body"`
	UserID int64   `json:"user_id"`
}
type UpdatePost struct {
	Title string  `json:"title"`
	Body  *string `json:"body"`
}

// Validations
func (f *NewPost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(100)),
		rule.Field(&f.Body, rule.Required),
		rule.Field(&f.UserID, rule.Required),
	)
}

func (f *UpdatePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(100)),
		rule.Field(&f.Body, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string][]models.Post{"data": posts})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPost]()
	if err != nil {
		return web.Fail(err)
	}

	post := models.Post{Title: form.Title, Body: form.Body, UserID: form.UserID}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]models.Post{"data": post})
}

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Data deleted successfully."})
}

func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdatePost]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &post, db.Values{
		"title": form.Title,
		"body":  form.Body,
	}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]models.Post{"data": post})
}
