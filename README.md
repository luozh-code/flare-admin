# 一、项目介绍
flare引擎的后端

# 二、运行
在macos环境中可以运行，linux环境中没有测试过，但是我使用的镜像应该均有amd64和arm64版本

##  2.1 数据库
启动数据库: 项目中的docker-compose.yml，比如我本地使用的`/Users/zyc/db_volume/pg/oteldemo/data`在该项目中使用`docker-compose up` (若需要关闭docker容器使用`docker-compose down`)  
修改volume路径为本地的路径  
`make migrate-up` 建表，但是次数数据库中没有任何数据

## 2.2 启动
先`go mod tidy`，拉取依赖
本地运行: `make run`

## 3.2 验证
请求
```text
GET http://127.0.0.1:8800/debug/hello # 如果能请求成功代表服务能够正常启动  
```