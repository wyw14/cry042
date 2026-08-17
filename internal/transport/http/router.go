package httptransport

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/wyw14/cry042/internal/application"
	"github.com/wyw14/cry042/internal/domain"
	"time"
)

type Handler struct {
	s *application.Studio
	v *validator.Validate
}

func New(s *application.Studio, ready func() error, m ...gin.HandlerFunc) *gin.Engine {
	h := &Handler{s, validator.New()}
	r := gin.New()
	r.Use(m...)
	r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.GET("/readyz", func(c *gin.Context) {
		if ready() != nil {
			c.JSON(503, gin.H{"status": "not_ready"})
			return
		}
		c.JSON(200, gin.H{"status": "ready"})
	})
	v := r.Group("/api/v1")
	v.POST("/drafts/generate", h.generate)
	v.POST("/contents/:id/transition", h.transition)
	v.POST("/contents/:id/overrides", h.override)
	v.POST("/exports", h.export)
	return r
}
func actor(c *gin.Context) string {
	if v := c.GetHeader("X-Actor-ID"); v != "" {
		return v
	}
	return "demo-editor"
}
func (h *Handler) generate(c *gin.Context) {
	var in application.GenerateDraft
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, 400, "INVALID_JSON", err)
		return
	}
	in.IdempotencyKey = c.GetHeader("Idempotency-Key")
	if err := h.v.Struct(in); err != nil {
		fail(c, 422, "VALIDATION_FAILED", err)
		return
	}
	out, err := h.s.Generate(c, in, actor(c))
	respond(c, out, err)
}
func (h *Handler) transition(c *gin.Context) {
	if role := c.GetHeader("X-Actor-Role"); role != "editor" && role != "reviewer" && role != "publisher" {
		fail(c, 403, "FORBIDDEN", errors.New("当前角色无权流转内容"))
		return
	}
	var in struct {
		To domain.ContentStatus `json:"to"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, 400, "INVALID_JSON", err)
		return
	}
	respond(c, gin.H{"ok": true}, h.s.Transition(c, c.Param("id"), in.To, actor(c)))
}
func (h *Handler) override(c *gin.Context) {
	var in struct{ Field, Value string }
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, 400, "INVALID_JSON", err)
		return
	}
	respond(c, gin.H{"ok": true}, h.s.Override(c, c.Param("id"), in.Field, in.Value, actor(c)))
}
func (h *Handler) export(c *gin.Context) {
	var in struct {
		IDs    []string `json:"ids"`
		Preset string   `json:"preset"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, 400, "INVALID_JSON", err)
		return
	}
	out, err := h.s.Export(context.Background(), in.IDs, in.Preset, actor(c))
	respond(c, out, err)
}
func respond(c *gin.Context, v any, err error) {
	if err == nil {
		c.JSON(200, v)
		return
	}
	status := 409
	code := "BUSINESS_CONFLICT"
	if errors.Is(err, domain.ErrAssetUnavailable) {
		code = "ASSET_UNAVAILABLE"
	}
	fail(c, status, code, err)
}
func fail(c *gin.Context, status int, code string, err error) {
	c.JSON(status, gin.H{"code": code, "message": err.Error(), "field_errors": []any{}, "request_id": c.GetString("request_id"), "timestamp": time.Now().UTC()})
}
