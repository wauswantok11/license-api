package frontweb

import (
	"github.com/gofiber/fiber/v2"

	"license-api/app"
	"license-api/module/frontweb/handler"
	"license-api/module/frontweb/repositories"
	"license-api/module/frontweb/services"
)

func Create(app *app.Context) error {
	repo, err := repositories.New(app)
	if err != nil {
		return err
	}
	svc := services.New(repo)
	handler := handler.NewHandler(svc)
	routerGroup := app.Router.Group(app.Config.App.PrefixPath)
	addRouter(routerGroup, handler)
	return nil
}

func addRouter(router fiber.Router, handler *handler.Handler) {
	v1 := router.Group("/v1")
	v1.Get("/account", handler.GetAccount)
}
