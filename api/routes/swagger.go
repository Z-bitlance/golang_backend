package routes

import (
	"net/http"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

// SetupSwaggerRoutes 设置Swagger文档路由
func SetupSwaggerRoutes(router *mux.Router) {
	// Swagger UI 路由
	router.PathPrefix("/swagger/").Handler(httpSwagger.Handler(
		httpSwagger.DeepLinking(true),
		httpSwagger.DocExpansion("none"),
		httpSwagger.DomID("swagger-ui"),
	))

	// API文档重定向
	router.HandleFunc("/docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/", http.StatusMovedPermanently)
	}).Methods("GET")

	// API文档JSON
	router.HandleFunc("/swagger/doc.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		// 这里会由swag生成实际的JSON内容
		w.Write([]byte(`{"swagger":"2.0","info":{"title":"Go Backend API","version":"1.0"}}`))
	}).Methods("GET")
}

