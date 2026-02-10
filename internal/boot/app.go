package boot

import (
	"net/http"
	auth_api "warehouse_back/internal/api/auth"
	reference_api "warehouse_back/internal/api/reference"
	warehouse_api "warehouse_back/internal/api/warehouse"
	"warehouse_back/internal/common/middleware"
	"warehouse_back/internal/data/models/containers"
	auth_repo "warehouse_back/internal/data/repositories/auth"
	references_repo "warehouse_back/internal/data/repositories/references"
	warehouse_repo "warehouse_back/internal/data/repositories/warehouse"
	"warehouse_back/internal/services"
	db "warehouse_back/internal/storage"
	"warehouse_back/internal/utils"

	"github.com/go-chi/chi/v5"
)

type App interface {
	Init() error

	Router() http.Handler
	Storage() *containers.Storages
}

type impl struct {
	Engine chi.Router

	Databases    *containers.Storages
	Repositories *containers.Repositories
	Services     *containers.Srv
	Controllers  *containers.Controllers
	Apis         *containers.Apis
}

func NewApp() (App, error) {
	app := &impl{}

	err := app.Init()
	if err != nil {
		return nil, err
	}

	return app, nil
}

func (a *impl) Router() http.Handler {
	return a.Engine
}

func (a *impl) Storage() *containers.Storages {
	return a.Databases
}

func (a *impl) Init() error {
	// databases
	db, err := initDatabases()
	if err != nil {
		return err
	}

	// repositories
	repo, err := initRepositories(*db)
	if err != nil {
		return err
	}

	// services
	s, err := initServices(*repo)
	if err != nil {
		return err
	}

	// chi init
	a.Engine = chi.NewRouter()

	// middlewares
	a.Engine.Use(middleware.ValidateBearerToken(repo.Auth))
	a.Engine.Use(middleware.ZapLogger())

	// controllers
	c, err := initControllers(*s)
	if err != nil {
		return err
	}

	// api
	api, err := initApis(a.Engine, *c)
	if err != nil {
		return err
	}

	a.Databases = db
	a.Repositories = repo
	a.Services = s
	a.Controllers = c
	a.Apis = api

	return nil
}

func initDatabases() (*containers.Storages, error) {
	postgres, err := db.Connect()
	if err != nil {
		return nil, utils.RegularError{
			Err: ErrDatabaseInit,
			Msg: err.Error(),
		}
	}

	cache, err := db.NewCacheDb()
	if err != nil {
		return nil, utils.RegularError{
			Err: ErrDatabaseInit,
			Msg: err.Error(),
		}
	}

	return &containers.Storages{
		Postgres: postgres,
		Cache:    cache,
	}, nil
}

func initRepositories(db containers.Storages) (*containers.Repositories, error) {
	if db.Postgres == nil || db.Cache == nil {
		return nil, ErrDatabaseInit
	}

	return &containers.Repositories{
		Auth:       auth_repo.NewAuthRepository(db.Postgres, db.Cache),
		Warehouse:  warehouse_repo.NewWarehouseRepository(db.Postgres, db.Cache),
		References: references_repo.NewReferencesRepository(db.Postgres, db.Cache),
	}, nil
}

func initServices(r containers.Repositories) (*containers.Srv, error) {
	serv := &containers.Srv{}

	if r.Auth != nil {
		serv.Auth = services.NewAuthService(r.Auth)
	} else {
		return nil, utils.RegularError{
			Err: ErrServicesInit,
			Msg: "failed auth. auth is nil",
		}
	}

	if r.Warehouse != nil {
		serv.Warehouse = services.NewWarehouseService(r.Warehouse)
	} else {
		return nil, utils.RegularError{
			Err: ErrServicesInit,
			Msg: "failed warehouse. warehouse is nil",
		}
	}

	if r.References != nil {
		serv.References = services.NewReferenceService(r.References)
	} else {
		return nil, utils.RegularError{
			Err: ErrServicesInit,
			Msg: "failed references. references is nil",
		}
	}

	return serv, nil
}

func initControllers(s containers.Srv) (*containers.Controllers, error) {
	auth, err := auth_api.NewAuthController(s.Auth)
	if err != nil {
		return nil, utils.RegularError{
			Err: ErrControllersInit,
			Msg: err.Error(),
		}
	}

	warehouse, err := warehouse_api.NewWarehouseController(s.Warehouse)
	if err != nil {
		return nil, utils.RegularError{
			Err: ErrControllersInit,
			Msg: err.Error(),
		}
	}

	references, err := reference_api.NewReferencesController(s.References)
	if err != nil {
		return nil, utils.RegularError{
			Err: ErrControllersInit,
			Msg: err.Error(),
		}
	}

	return &containers.Controllers{
		Auth:       auth,
		Warehouse:  warehouse,
		References: references,
	}, nil
}

func initApis(e chi.Router, c containers.Controllers) (*containers.Apis, error) {
	auth := auth_api.NewAuthApi(e, c.Auth)
	warehouse := warehouse_api.NewWarehouseApi(e, c.Warehouse)
	references := reference_api.NewReferenceApi(e, c.References)

	return &containers.Apis{
		Auth:       *auth,
		Warehouse:  *warehouse,
		References: *references,
	}, nil
}
