package configs

//
//import (
//	"net/http"
//	"time"
//
//	"github.com/DainXOR/go-logger"
//	"github.com/go-chi/chi/v5"
//	"github.com/go-chi/chi/v5/middleware"
//)
//
//type Application struct {
//	Port string
//}
//
//func (app *Application) Mount() http.Handler {
//	logger.Infof("Initializing router...")
//	r := chi.NewRouter()
//
//	r.Use(middleware.RequestID)
//	r.Use(middleware.RealIP)
//	r.Use(middleware.Logger)
//	r.Use(middleware.Recoverer)
//	r.Use(middleware.Timeout(60 * time.Second))
//	r.Use(middleware.Heartbeat("/ping"))
//
//	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
//		logger.Infof("Inside the endpoint")
//		w.Write([]byte("Hello World!"))
//	})
//
//	logger.Infof("Router created")
//	return r
//}
//
//func (app *Application) Run(h http.Handler) error {
//	srv := &http.Server{
//		Addr:         app.Port,
//		Handler:      h,
//		WriteTimeout: 30 * time.Second,
//		ReadTimeout:  10 * time.Second,
//		IdleTimeout:  time.Minute,
//	}
//
//	logger.Infof("Starting app at %s", app.Port)
//	return srv.ListenAndServe()
//}
