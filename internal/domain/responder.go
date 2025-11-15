package domain

import "net/http"

type RespondProvider interface {
	OutputJSON(w http.ResponseWriter, responseData interface{})
	ErrorBadRequest(w http.ResponseWriter, err error)
	ErrorConflict(w http.ResponseWriter, err error)
	ErrorForbidden(w http.ResponseWriter, err error)
	ErrorUnauthorized(w http.ResponseWriter, err error)
	ErrorInternal(w http.ResponseWriter, err error)
}
