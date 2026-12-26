package collection

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/http/respond"
)

var unknownFormat = respond.Define(http.StatusBadRequest, "collection_format", respond.Admin)

type Handler struct {
	catalog func() Catalog
	log     *slog.Logger
}

type Deps struct {
	// Catalog is read on each export: the admin site's own routes are known
	// only once its route table is built.
	Catalog func() Catalog
	Log     *slog.Logger
}

func New(deps Deps) *Handler {
	return &Handler{catalog: deps.Catalog, log: deps.Log}
}

// Export downloads the collection, ?format=postman (the default) or bruno.
func (h *Handler) Export(c *gin.Context) {
	catalog := h.catalog()
	switch c.DefaultQuery("format", "postman") {
	case "postman":
		data, err := catalog.Postman()
		if err != nil {
			respond.Failure(c, h.log, err, "writing the Postman collection failed")
			return
		}
		c.Header("Content-Disposition", `attachment; filename="`+fileName(catalog.Name)+`.postman_collection.json"`)
		c.Data(http.StatusOK, "application/json", data)
	case "bruno":
		data, err := catalog.Bruno()
		if err != nil {
			respond.Failure(c, h.log, err, "writing the Bruno collection failed")
			return
		}
		c.Header("Content-Disposition", `attachment; filename="`+fileName(catalog.Name)+` bruno.zip"`)
		c.Data(http.StatusOK, "application/zip", data)
	default:
		respond.Fail(c, unknownFormat)
	}
}
