package http

import "errors"

func (s *FlareHttpServer) RegisterRoute() error {
	eng := s.engine
	if eng == nil {
		return errors.New("engine is nil")
	}
	debugG := eng.Group("/debug")
	{
		debugG.GET("/hello", Wrapper(HelloWorld))
	}

	micro := eng.Group("/micro")
	{
		micro.GET("/pattern/all", Wrapper(GetAllPattern))
	}
	return nil
}
