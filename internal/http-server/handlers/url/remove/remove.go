package remove

import (
	"log/slog"
	"net/http"
	resp "url-shortener/internal/lib/api/response"
	"url-shortener/internal/lib/logger/sl"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type Response struct {
	resp.Response
	Alias string `json:"alias"`
}

type URLRemover interface {
	RemoveURL(alias string) error
}

func New(log *slog.Logger, remover URLRemover) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		const op = "handlers.url.remove.New"

		log = log.With(
			slog.String("operation", op),
			slog.String("request_id", middleware.GetReqID(request.Context())),
		)

		alias := chi.URLParam(request, "alias")
		if alias == "" {
			log.Info("alias is empty")

			render.JSON(writer, request, resp.Error("empty alias"))

			return
		}

		err := remover.RemoveURL(alias)
		if err != nil {
			log.Error("failed to remove url", slog.String("alias", alias), sl.Err(err))

			render.JSON(writer, request, resp.Error("internal server error"))

			return
		}

		log.Info("successfully removed url", slog.String("alias", alias))

		render.JSON(writer, request, Response{
			Response: resp.Success(),
			Alias:    alias,
		})
	}
}
