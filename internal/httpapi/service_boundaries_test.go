package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	adminconf "buy-ticket/api-bgmanage/conf"
	admin "buy-ticket/api-bgmanage/controller"
	bookingconf "buy-ticket/api-booking/conf"
	booking "buy-ticket/api-booking/controller"
	"buy-ticket/internal/httpapi"

	"github.com/gin-gonic/gin"
)

func TestStandaloneServicesExposeTheirOwnRoutes(t *testing.T) {
	cases := []struct {
		name       string
		scope      httpapi.SwaggerScope
		register   func(gin.IRouter)
		protected  string
		other      string
		documented string
	}{
		{
			name:  "booking",
			scope: httpapi.BookingSwagger,
			register: func(router gin.IRouter) {
				booking.Register(router, bookingconf.HTTP{}, nil, nil, nil, nil)
			},
			protected:  "/me",
			other:      "/admin/me",
			documented: "/queue/join",
		},
		{
			name:  "admin",
			scope: httpapi.AdminSwagger,
			register: func(router gin.IRouter) {
				admin.Register(router, adminconf.HTTP{}, nil, nil, nil)
			},
			protected:  "/admin/me",
			other:      "/me",
			documented: "/admin/me",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			if err := httpapi.RegisterCommonRoutes(router, false, tc.scope); err != nil {
				t.Fatal(err)
			}
			tc.register(router)
			for path, want := range map[string]int{
				"/healthz":   http.StatusOK,
				tc.protected: http.StatusUnauthorized,
				tc.other:     http.StatusNotFound,
			} {
				response := httptest.NewRecorder()
				router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
				if response.Code != want {
					t.Errorf("GET %s = %d, want %d", path, response.Code, want)
				}
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil))
			var spec struct {
				Paths map[string]json.RawMessage
			}
			if response.Code != http.StatusOK {
				t.Fatalf("Swagger status = %d", response.Code)
			}
			if err := json.Unmarshal(response.Body.Bytes(), &spec); err != nil {
				t.Fatal(err)
			}
			if _, exists := spec.Paths[tc.documented]; !exists {
				t.Errorf("Swagger omits %s", tc.documented)
			}
			for path := range spec.Paths {
				isAdmin := path == "/admin" || strings.HasPrefix(path, "/admin/")
				if isAdmin != (tc.scope == httpapi.AdminSwagger) {
					t.Errorf("Swagger includes a path from the other service: %s", path)
				}
			}
		})
	}
}
