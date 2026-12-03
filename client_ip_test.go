package paypocket_test

import (
	"net/netip"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	paypocket "github.com/toneflix/laravel-pay-pocket-go"
)

func withDepositRoute() laraveltest.Option {
	return laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Routes.Web = func(route *routing.Router, _ *config.Config) {
			route.Get("/deposit", func(r *web.Request) *web.Response {
				user := User{Name: "Taylor"}
				if err := model.Create(r, &user); err != nil {
					return web.Fail(err)
				}

				if _, err := paypocket.Deposit(r, paypocket.OwnerOf(&user), "wallet_main", dec("15"), ""); err != nil {
					return web.Fail(err)
				}

				return web.Text("ok")
			})
		}
	})
}

func TestADepositInARequestLogsTheClientIP(t *testing.T) {
	client := newApp(t, withDepositRoute())

	client.WithIP("203.0.113.7").Get("/deposit").AssertOK()

	log := must[paypocket.WalletsLog](t)(model.Query[paypocket.WalletsLog]().First(client.Context()))
	if log.IP == nil || *log.IP != netip.MustParseAddr("203.0.113.7") {
		t.Fatalf("expected the client IP, got %v", log.IP)
	}
}

func TestWorkCanRunForAClientIPOutsideARequest(t *testing.T) {
	ctx := newApp(t).Context()
	user := newUser(t, ctx, "Taylor")
	ip := netip.MustParseAddr("10.0.0.1")

	must[bool](t)(paypocket.Deposit(paypocket.WithClientIP(ctx, ip), user, "wallet_main", dec("5"), ""))

	log := must[paypocket.WalletsLog](t)(model.Query[paypocket.WalletsLog]().First(ctx))
	if log.IP == nil || *log.IP != ip {
		t.Fatalf("expected %s, got %v", ip, log.IP)
	}

	if paypocket.ClientIP(ctx) != nil {
		t.Fatal("expected no client IP outside a request")
	}
}
