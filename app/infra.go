package app

// Future infrastructure goes here. Pattern for each resource:
//  1. open the connection using a.cfg
//  2. Supply it into the container so adapters can depend on it
//  3. register a closer so StartHTTPHandler releases it on shutdown

func (a *BaseApp) initDatabase() error {
	// db, err := sql.Open("pgx", a.cfg.DatabaseURL)
	// if err != nil { return err }
	// if err := Supply(a.container, db); err != nil { return err }
	// a.closers = append(a.closers, func(context.Context) error { return db.Close() })
	return nil
}

func (a *BaseApp) initRedis() error {
	// rdb := redis.NewClient(&redis.Options{Addr: a.cfg.RedisAddr})
	// if err := Supply(a.container, rdb); err != nil { return err }
	// a.closers = append(a.closers, func(context.Context) error { return rdb.Close() })
	return nil
}
