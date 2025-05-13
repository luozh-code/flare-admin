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
		micro.GET("pattern/result/all", Wrapper(GetAllPatternMatchResult))
		micro.POST("/pattern/result/add", Wrapper(AddPatternResult))
	}
	reversesh := eng.Group("/reversesh")
	{
		reversesh.GET("/config/all", Wrapper(GetAllReverseShConfig))
		reversesh.POST("/config/add", Wrapper(AddReverseConfig))
		reversesh.POST("/enable", Wrapper(EnableReverseSh))
	}
	return nil
}
