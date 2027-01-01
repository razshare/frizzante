package servers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/scopes"
)

// Start starts a server.
func Start(opt Options) (err error) {
	crs := opt.Cors
	its := opt.Routes
	crt := opt.Certificate
	key := opt.Key
	erl := opt.ErrorLog
	ifl := opt.InfoLog
	adr := opt.Address
	rto := opt.ReadTimeout
	wto := opt.WriteTimeout
	mhb := opt.MaxHeaderBytes
	if erl == nil {
		erl = log.New(os.Stderr, "[error]: ", log.Ldate|log.Ltime)
	}
	if ifl == nil {
		ifl = log.New(os.Stdout, "[info]: ", log.Ldate|log.Ltime)
	}
	if adr == "" {
		adr = "127.0.0.1:8080"
	}
	if rto <= 0 {
		rto = 30 * time.Second
	}
	if wto <= 0 {
		wto = 30 * time.Second
	}
	if mhb <= 0 {
		mhb = 1024 * 1024 * 2 //2MB
	}
	srv := &http.Server{
		Addr:           adr,
		Handler:        http.NewServeMux(),
		ReadTimeout:    rto,
		WriteTimeout:   wto,
		MaxHeaderBytes: mhb,
		ErrorLog:       erl,
	}
	ctx := context.Background()
	sig, stp := signal.NotifyContext(
		ctx,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
		syscall.SIGKILL,
	)
	defer stp()
	go func() {
		<-sig.Done()
		ifl.Println("attempting to shut down server gracefully...")
		err = errors.Join(err, srv.Close())
	}()
	hnd := srv.Handler.(*http.ServeMux)
	for _, rou := range its {
		s := scopes.Scope{}
		hnd.HandleFunc(rou.Pattern, func(w http.ResponseWriter, r *http.Request) {
			if err := crs.Check(r); err != nil {
				srv.ErrorLog.Printf(
					"servers.Start: CORS check failed: %v",
					err,
				)
				return
			}
			for _, grd := range rou.Guards {
				var ok bool
				if grd.Handler(s, r, w, func() { ok = true }); !ok {
					if grd.Name == "" {
						ifl.Printf("an unnamed guard blocked the request on route %s", rou.Pattern)
					} else {
						ifl.Printf("guard %s blocked the request on route %s", grd.Name, rou.Pattern)
					}
					return
				}
			}
			rou.Handler(s, r, w)
		})
	}
	if crt != "" && key != "" {
		ifl.Printf("server bound to address https://%s", srv.Addr)
		if err = srv.ListenAndServeTLS(crt, key); err != nil {
			if errors.Is(err, http.ErrServerClosed) {
				err = nil
				ifl.Println("shutting down server")
				return
			}
			return
		}
	} else {
		ifl.Printf("server bound to address http://%s", srv.Addr)
		if err = srv.ListenAndServe(); err != nil {
			if errors.Is(err, http.ErrServerClosed) {
				err = nil
				ifl.Println("shutting down server")
				return
			}
			return
		}
	}
	return
}
