# 一、项目介绍
flare引擎的后端

# 二、运行
在macos环境中可以运行，linux环境中没有测试过，但是我使用的镜像应该均有amd64和arm64版本
启动数据库: 参见otelDemo项目中的docker-compose.yml，在该项目中使用`docker-compose up` (若需要关闭docker容器使用`docker-compose down`)
本地运行: `make run`