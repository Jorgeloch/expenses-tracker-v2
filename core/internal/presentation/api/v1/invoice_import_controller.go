package v1

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	docs "github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1"
)

// heartbeat is how often an idle event stream gets a comment line.
const heartbeat = 15 * time.Second

// multipartOverhead is room for the form's other fields and boundaries on top of the file.
const multipartOverhead = 1 << 20

// InvoiceImportController implements docs.InvoiceImportController.
type InvoiceImportController struct {
	upload  invoiceimport.UploadInvoice
	list    invoiceimport.ListInvoiceImports
	get     invoiceimport.GetInvoiceImport
	watch   invoiceimport.WatchInvoiceImport
	confirm invoiceimport.ConfirmInvoiceImport
}

var _ docs.InvoiceImportController = InvoiceImportController{}

// NewInvoiceImportController builds the controller from the v1 dependencies.
func NewInvoiceImportController(deps Deps) InvoiceImportController {
	return InvoiceImportController{
		upload: deps.UploadInvoice, list: deps.ListInvoiceImports, get: deps.GetInvoiceImport,
		watch: deps.WatchInvoiceImport, confirm: deps.ConfirmInvoiceImport,
	}
}

// Upload handles POST /bank-accounts/:id/invoices.
func (ctl InvoiceImportController) Upload(c *gin.Context) {
	limit := ctl.upload.MaxUploadBytes()
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit+multipartOverhead)
	header, err := c.FormFile("file")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			shared.RespondError(c, domainerr.Validation("the file is larger than %d MiB", limit>>20))
			return
		}
		shared.RespondError(c, domainerr.Validation("send the invoice PDF in the `file` field of a multipart form"))
		return
	}
	file, err := header.Open()
	if err != nil {
		shared.RespondError(c, err)
		return
	}
	defer file.Close()

	out, err := ctl.upload.Execute(c.Request.Context(), dto.UploadInvoiceRequestDTO{
		BankAccountID: c.Param("id"),
		Competence:    c.PostForm("competence"),
		FileName:      header.Filename,
		File:          file,
	})
	if err == nil {
		c.Header("Location", BasePath+"/imports/"+out.ExecutionID)
	}
	shared.Respond(c, http.StatusAccepted, out, err)
}

// List handles GET /imports.
func (ctl InvoiceImportController) List(c *gin.Context) {
	var req dto.ListInvoiceImportsRequestDTO
	if !shared.BindQuery(c, &req) {
		return
	}
	out, err := ctl.list.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}

// Get handles GET /imports/:id.
func (ctl InvoiceImportController) Get(c *gin.Context) {
	out, err := ctl.get.Execute(c.Request.Context(), c.Param("id"))
	shared.Respond(c, http.StatusOK, out, err)
}

// Events handles GET /imports/:id/events.
func (ctl InvoiceImportController) Events(c *gin.Context) {
	w, err := ctl.watch.Execute(c.Request.Context(), c.Param("id"))
	if err != nil {
		shared.RespondError(c, err)
		return
	}
	defer w.Stop()

	shared.StartSSE(c)
	if !shared.WriteSSE(c, "status", w.Current) || w.Current.Final {
		return
	}
	ticker := time.NewTicker(heartbeat)
	defer ticker.Stop()
	for {
		select {
		case <-c.Request.Context().Done():
			return
		case e, ok := <-w.Updates:
			if !ok || !shared.WriteSSE(c, "status", e) || e.Final {
				return
			}
		case <-ticker.C:
			if !shared.WriteSSEComment(c, "keep-alive") {
				return
			}
		}
	}
}

// Confirm handles POST /imports/:id/confirm.
func (ctl InvoiceImportController) Confirm(c *gin.Context) {
	var req dto.ConfirmInvoiceImportRequestDTO
	if !shared.BindJSON(c, &req) {
		return
	}
	req.ID = c.Param("id")
	out, err := ctl.confirm.Execute(c.Request.Context(), req)
	shared.Respond(c, http.StatusOK, out, err)
}
