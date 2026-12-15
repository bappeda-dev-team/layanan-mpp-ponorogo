package bootstrap

import (
	"context"
	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
	"log"
	absensiHandler "mpp-be-consent/internal/absensi/handler"
	absensiRepo "mpp-be-consent/internal/absensi/repository"
	absensiService "mpp-be-consent/internal/absensi/service"
	"mpp-be-consent/internal/antrean"
	authhttp "mpp-be-consent/internal/auth/handler"
	authinfra "mpp-be-consent/internal/auth/repository"
	"mpp-be-consent/internal/auth/repository/redissecurity"
	authapp "mpp-be-consent/internal/auth/service"
	"mpp-be-consent/internal/bootstrap/dbsetup"
	cataloghttp "mpp-be-consent/internal/catalog/handler"
	cataloginfra "mpp-be-consent/internal/catalog/repository"
	catalogapp "mpp-be-consent/internal/catalog/service"
	hariliburHandler "mpp-be-consent/internal/harilibur/handler"
	hariliburRepo "mpp-be-consent/internal/harilibur/repository"
	hariliburService "mpp-be-consent/internal/harilibur/service"
	jadwalHandler "mpp-be-consent/internal/jadwal/handler"
	jadwalRepo "mpp-be-consent/internal/jadwal/repository"
	jadwalService "mpp-be-consent/internal/jadwal/service"
	loketHandler "mpp-be-consent/internal/loket/handler"
	loketRepo "mpp-be-consent/internal/loket/repository"
	loketService "mpp-be-consent/internal/loket/service"
	"mpp-be-consent/internal/ossimport"
	pegawaiHandler "mpp-be-consent/internal/pegawai/handler"
	pegawaiRepo "mpp-be-consent/internal/pegawai/repository"
	pegawaiService "mpp-be-consent/internal/pegawai/service"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/internal/platform/pii"
	"mpp-be-consent/internal/platform/redisclient"
	"mpp-be-consent/internal/platform/security/password"
	"mpp-be-consent/internal/platform/swagger"
	"mpp-be-consent/internal/registration/handler"
	"mpp-be-consent/internal/registration/repository"
	"mpp-be-consent/internal/registration/service"
	"mpp-be-consent/internal/role"
	shiftpenugasanHandler "mpp-be-consent/internal/shiftpenugasan/handler"
	shiftpenugasanRepo "mpp-be-consent/internal/shiftpenugasan/repository"
	shiftpenugasanService "mpp-be-consent/internal/shiftpenugasan/service"
	userHandler "mpp-be-consent/internal/user/handler"
	userRepo "mpp-be-consent/internal/user/repository"
	userService "mpp-be-consent/internal/user/service"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/apperror"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func Run() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatal("Unable to read .env")
	}
	if os.Getenv("APP_ENV") != "development" {
		log.Fatal("Dummy backend requires APP_ENV=development; production disabled")
	}
	basic, err := httpserver.NewBasicCredentials(os.Getenv("BASIC_AUTH_USERNAME"), os.Getenv("BASIC_AUTH_PASSWORD"))
	if err != nil {
		log.Fatal(err)
	}
	if _, err := pii.Load(); err != nil {
		log.Fatal(err)
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}
	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		log.Fatal("database configuration failed")
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	err = db.PingContext(ctx)
	cancel()
	if err != nil {
		log.Fatal("database unavailable")
	}
	setupCtx, setupCancel := context.WithTimeout(context.Background(), 30*time.Second)
	err = dbsetup.Run(setupCtx, db)
	setupCancel()
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	redisDB, err := redisclient.FromEnv()
	if err != nil {
		log.Fatal(err)
	}
	defer redisDB.Close()
	security := redissecurity.New(redisDB, os.Getenv("REDIS_NAMESPACE"))
	redisCtx, redisCancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err = redisDB.Ping(redisCtx).Err(); err != nil {
		redisCancel()
		log.Fatal("Cannot connect to Redis. Check REDIS_URL/REDIS_ADDR configuration.")
	}
	if err = security.ImportLoginState(redisCtx, db, time.Now()); err != nil {
		redisCancel()
		log.Fatal("Cannot initialize Redis authentication state")
	}
	redisCancel()
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	_ = r.SetTrustedProxies(nil)
	r.Use(httpserver.ErrorLogger(), apiresponse.Recovery(), httpserver.Common())
	r.Use(func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		allowed := os.Getenv("CORS_ORIGIN")
		if allowed == "" {
			allowed = "http://localhost:3000"
		}
		c.Writer.Header().Add("Vary", "Origin")
		if origin == allowed || origin == "https://layanan-mpp-fe-png.zeabur.app" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Registration-Code")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Expose-Headers", "X-Request-ID, X-Pagination-Page, X-Pagination-Limit, X-Pagination-Total")
		}
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})
	swagger.Register(r, basic)
	auth := authhttp.Handler{Basic: basic, Service: authapp.Service{Repo: authinfra.Repository{DB: db}, Security: security, Passwords: password.Hasher{}, Now: time.Now, TTL: 12 * time.Hour}}
	userAuth := userService.Service{Repo: userRepo.Repository{DB: db}, Passwords: password.Hasher{}, Auth: auth.Service, Now: time.Now}
	auth.UserAuthenticate = userAuth.Authenticate
	r.Use(auth.Optional())
	userHandler.Handler{Service: userAuth, Basic: basic}.Register(r)
	h := handler.Handler{Service: service.Service{Repo: repository.Repository{DB: db}, Now: time.Now}}
	h.Register(r)
	antrean.Store{DB: db, AllowOffDateCheckIn: os.Getenv("DEV_ALLOW_OFF_DATE_CHECK_IN") == "true"}.Register(r, time.Now)
	auth.Register(r)
	ossimport.Handler{DB: db}.Register(r)
	jadwalHandler.Handler{Service: jadwalService.Service{Repo: jadwalRepo.Repository{DB: db}, Now: time.Now}}.Register(r)
	hariliburHandler.Handler{Service: hariliburService.Service{Repo: hariliburRepo.Repository{DB: db}}}.Register(r)

	pegawaiHandler.Handler{Service: pegawaiService.Service{Repo: pegawaiRepo.Repository{DB: db}, Passwords: password.Hasher{}}}.Register(r)
	role.Handler{Repo: role.Repository{DB: db}}.Register(r)
	loketHandler.Handler{Service: loketService.Service{Repo: loketRepo.Repository{DB: db}}}.Register(r)
	shiftpenugasanHandler.Handler{Service: shiftpenugasanService.Service{Repo: shiftpenugasanRepo.Repository{DB: db}}}.Register(r)
	absensiHandler.Handler{Service: absensiService.Service{Repo: absensiRepo.Repository{DB: db}}}.Register(r)
	cataloghttp.WorkflowHandler{Service: catalogapp.WorkflowService{Repo: cataloginfra.Repository{DB: db}, Now: time.Now}}.Register(r)
	cataloghttp.Handler{Service: catalogapp.Service{Repo: cataloginfra.Repository{DB: db}}}.Register(r)
	cataloghttp.TypeHandler{Service: catalogapp.TypeService{Repo: cataloginfra.Repository{DB: db}, Now: time.Now}}.Register(r)
	r.GET("/ready", func(c *gin.Context) {
		if db.PingContext(c.Request.Context()) != nil {
			handler.Reply(c, 503, "DATABASE_UNAVAILABLE", nil)
			return
		}
		if err := redisDB.Ping(c.Request.Context()).Err(); err != nil {
			apiresponse.Fail(c, apperror.Unavailable("Redis belum siap"))
			return
		}
		handler.Reply(c, 200, "Berhasil", gin.H{"database": "ready", "redis": "ready"})
	})
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	srv := &http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		log.Printf("backend listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
