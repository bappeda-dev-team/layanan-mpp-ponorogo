package antrean

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/platform/httpserver"
	registration "mpp-be-consent/internal/registration/service"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/apperror"
	"mpp-be-consent/pkg/httpinput"
)

func (s Store) Register(r *gin.Engine, clock func() time.Time) {
	jakarta := time.FixedZone("WIB", 7*60*60)
	date := func(now time.Time) string { return now.In(jakarta).Format(time.DateOnly) }
	r.POST("/api/v1/antrean/check-in", staff, func(c *gin.Context) {
		var input struct {
			Code    string `json:"code"`
			Barcode string `json:"barcode_token"`
			Manual  string `json:"manual_code"`
		}
		if !httpinput.Bind(c, &input) {
			return
		}
		if input.Code != "" {
			if input.Barcode != "" || input.Manual != "" {
				apiresponse.Fail(c, apperror.BadRequest("Kirim hanya satu kode check-in"))
				return
			}
			code := strings.TrimSpace(input.Code)
			if len(code) == 48 {
				input.Barcode = code
			} else {
				input.Manual = code
			}
		}
		input.Manual = strings.ToUpper(strings.TrimSpace(input.Manual))
		hash := ""
		switch {
		case input.Manual == "" && len(input.Barcode) == 48 && strings.Trim(input.Barcode, "0123456789abcdef") == "":
			hash = registration.Hash(input.Barcode)
		case input.Barcode == "" && len(input.Manual) == 8 && strings.Trim(input.Manual, "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789") == "":
		default:
			apiresponse.Fail(c, apperror.BadRequest("Kirim satu kode check-in yang valid pada field code, barcode_token, atau manual_code"))
			return
		}
		actor, _ := identity.FromContext(c.Request.Context())
		now := clock()
		out, err := s.checkIn(c.Request.Context(), actor, hash, input.Manual, date(now), now)
		respond(c, out, err)
	})
	r.GET("/api/v1/antrean/monitor/:kodeGerai", func(c *gin.Context) {
		out, err := s.monitor(c.Request.Context(), c.Param("kodeGerai"), date(clock()))
		respond(c, out, err)
	})
	r.GET("/api/v1/antrean/:id/cetak", staff, func(c *gin.Context) {
		ticketID, ok := routeID(c)
		if !ok {
			return
		}
		actor, _ := identity.FromContext(c.Request.Context())
		ticket, err := s.printableTicket(c.Request.Context(), actor, ticketID)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		document, err := ticket.render(jakarta)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		c.Data(200, "text/html; charset=utf-8", document)
	})
	r.GET("/api/v1/antrean/:id/riwayat", staff, func(c *gin.Context) {
		id, ok := routeID(c)
		if !ok {
			return
		}
		actor, _ := identity.FromContext(c.Request.Context())
		out, err := s.history(c.Request.Context(), actor, id)
		respond(c, out, err)
	})
	operator := r.Group("/api/v1/operator/antrean", httpserver.Only(identity.Operator))
	operator.GET("", func(c *gin.Context) {
		actor, _ := identity.FromContext(c.Request.Context())
		now := clock()
		out, err := s.operatorTickets(c.Request.Context(), actor, date(now), now)
		respond(c, out, err)
	})
	operator.POST("/next", func(c *gin.Context) {
		actor, _ := identity.FromContext(c.Request.Context())
		now := clock()
		out, err := s.change(c.Request.Context(), actor, date(now), now, 0, "next")
		respond(c, out, err)
	})
	operator.POST("/:id/:action", func(c *gin.Context) {
		id, ok := routeID(c)
		if !ok {
			return
		}
		action := c.Param("action")
		switch action {
		case "recall", "start", "complete", "await":
		default:
			apiresponse.Fail(c, apperror.BadRequest("Tindakan antrean tidak valid"))
			return
		}
		actor, _ := identity.FromContext(c.Request.Context())
		now := clock()
		out, err := s.change(c.Request.Context(), actor, date(now), now, id, action)
		respond(c, out, err)
	})
}

func staff(c *gin.Context) {
	actor, ok := identity.FromContext(c.Request.Context())
	if !ok {
		apiresponse.Fail(c, apperror.Unauthorized("Login petugas diperlukan"))
		return
	}
	if actor.Role != identity.SuperAdmin && ((actor.Role != identity.AdminIPP && actor.Role != identity.Operator) || actor.KodeIPP == nil || *actor.KodeIPP == "") {
		apiresponse.Fail(c, apperror.Forbidden("Akun petugas tidak berwenang"))
		return
	}
	c.Next()
}

func routeID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		apiresponse.Fail(c, apperror.BadRequest("ID antrean tidak valid"))
		return 0, false
	}
	return id, true
}

func respond(c *gin.Context, out any, err error) {
	if err != nil {
		apiresponse.Fail(c, err)
		return
	}
	apiresponse.Write(c, 200, "Berhasil", out)
}
