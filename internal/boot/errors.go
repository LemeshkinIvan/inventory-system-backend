package boot

import "errors"

var (
	ErrDatabaseInit     = errors.New("postgres or cache was nil")
	ErrServicesInit     = errors.New("services initialization failed with error")
	ErrRepositoriesInit = errors.New("repositories initialization failed with error")
	ErrControllersInit  = errors.New("controllers initialization failed with error")
	ErrApisInit         = errors.New("apis initialization failed with error")

	ErrAppInit = errors.New("app initialization failed with error")
)
