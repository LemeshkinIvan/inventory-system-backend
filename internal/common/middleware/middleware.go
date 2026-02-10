package middleware

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	auth_repo "warehouse_back/internal/data/repositories/auth"
	"warehouse_back/internal/utils"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

func ZapLogger() func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Логируем запрос
			utils.Log.Info("incoming request",
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
				zap.String("query", r.URL.RawQuery),
				zap.String("client_ip", r.RemoteAddr),
				zap.String("user_agent", r.UserAgent()),
			)

			// Вызов следующего middleware / handler-а
			next.ServeHTTP(w, r)
		})
	}
}

func ValidateIntPath(next http.Handler, queryName string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := chi.URLParam(r, queryName)

		if len(path) == 0 {
			http.Error(w, "path was empty", http.StatusBadRequest)
			utils.Log.Info("ValidateIntPath", zap.String("", ""))
			return
		}

		if _, err := strconv.Atoi(path); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			utils.Log.Info("ValidateIntPath", zap.String("", ""))
			return
		}

		ctx := context.WithValue(r.Context(), queryName, path)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ValidateStringPath(next http.Handler, pathName string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := chi.URLParam(r, pathName)

		if len(path) == 0 {
			http.Error(w, "path was empty", http.StatusBadRequest)
			utils.Log.Info("ValidateStringPath")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// multy
func ValidateStringQueries(next http.Handler, params ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, p := range params {
			//fmt.Sprintf(valueWasEmptyError, p)
			v := r.URL.Query().Get(p)
			if v == "" {
				http.Error(w, "query was empty", http.StatusBadRequest)
				//utils.Log.Info("ValidateStringQueries")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// single
func ValidateStringQuery(next http.Handler, queryName string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Query().Get(queryName)

		if len(path) == 0 {
			http.Error(w, "query was empty", http.StatusBadRequest)
			//utils.Log.Info("query was empty")
			return
		}

		next.ServeHTTP(w, r)
	})
}

func ValidateBearerToken(auth auth_repo.AuthRepository) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/auth/") || r.URL.Path == "/auth/refresh" {
				next.ServeHTTP(w, r)
				return
			}

			token := r.Header.Get("Authorization")
			if len(token) == 0 {
				http.Error(w, "empty token", http.StatusUnauthorized)
				return
			}

			cleanToken := strings.TrimPrefix(token, "Bearer ")
			if err := auth.CheckActiveTokenUserOrNot(cleanToken); err != nil {
				http.Error(w, err.Error(), http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// code must be in a header
func ValidateCodePath(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := chi.URLParam(r, "code")

		if len(path) != 6 {
			http.Error(w, "code was empty", http.StatusBadRequest)
			//utils.Log.Info("code was empty")
			return
		}

		next.ServeHTTP(w, r)
	})
}
