package users

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewUser struct {
	Name 		string `json:"name"`
	Email 		string `json:"email"`
	Password 	string `json:"password"`
}

func (f *NewUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required),
		rule.Field(&f.Email, rule.Required),
		rule.Field(&f.Password, rule.Required),
	)
}

func Index(r *web.Request) *web.Response{
	users, err := model.Query[models.User]().Latest("created_at").Get(r)
	if err != nil{
		return web.Fail(err)
	}

	return web.JSON(map[string][]models.User{"data": users})
}

func Store(r *web.Request) *web.Response{
	form, err := r.Validate[NewUser]()
	if err != nil{
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: form.Password}
	if err := model.Create(r, &user); err != nil{
		return web.Fail(err)
	}

	return web.JSON(map[string]models.User{"data": user})
}
