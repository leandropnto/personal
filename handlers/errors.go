package handlers

import (
	"errors"

	"go.laravel.com/web"

	"app/actions"
)

func Fail(r *web.Request, err error) *web.Response {
	var input *actions.InputError
	if errors.As(err, &input) {
		if r.WantsJSON() && input.Conflict {
			return web.JSON(map[string]string{"message": input.Message}).WithStatus(409)
		}
		return web.Invalid(input.Field, input.Message)
	}
	return web.Fail(err)
}
