# 短链接项目

## 搭建项目的骨架

### 1. 建库建表

  新建发号器表
  ```sql
  CREATE TABLE `sequence` (
                            `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                            `stub` varchar(1) NOT NULL,
                            `timestamp` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                            PRIMARY KEY (`id`),
                            UNIQUE KEY `idx_uniq_stub` (`stub`)
  ) ENGINE=MyISAM DEFAULT CHARSET=utf8 COMMENT = '序号表';
   ```
  新建长链接短链接映射表
  ```sql
 CREATE TABLE `short_url_map` (
                                 `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
                                 `create_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                                 `create_by` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '创建者',
                                 `is_del` tinyint UNSIGNED NOT NULL DEFAULT '0' COMMENT '是否删除：0正常1删除',
                                 `lurl` varchar(2048) DEFAULT NULL COMMENT '⻓长链接',
                                 `md5` char(32) DEFAULT NULL COMMENT '⻓长链接MD5',
                                 `surl` varchar(11) DEFAULT NULL COMMENT '短链接',
                                 PRIMARY KEY (`id`),
                                 INDEX(`is_del`),
                                 UNIQUE(`md5`),
                                 UNIQUE(`surl`)
  )ENGINE=INNODB DEFAULT CHARSET=utf8mb4 COMMENT = '⻓长短链映射表';
  ```

### 2. 搭建go-zero框架的骨架

编写`api`文件，使用goctl命令生成代码
 ```api
/*
短链接项目
author: camellia
*/
type (
    ConvertRequest {
        LongUrl string `json:"longUrl"`
    }
    ConvertResponse{
        ShortUrl string `json:"shortUrl"`
    }
    ShowRequest{
        ShortUrl string `json:"shortUrl"`
    }
    ShowResponse{
        LongUrl string `json:"longUrl"`
    }
)

service shortener-api {
    @handler ConvertHandler
    post /convert (ConvertRequest) returns (ConvertResponse)
    @handler ShowHandler
    post /shortUrl (ShowRequest) returns (ShowResponse)
}
```
根据api文件生成go代码
```bash
goctl api go -api shortener.api -dir .
```
### 3. 根据数据表生成model层代码
```bash
goctl model mysql datasource -url="root:123456@tcp(127.0.0.1:3306)/zero_db" -table="sequence,short_url_map" -dir="./model"
```
### 4. 下载项目依赖
```bash
go mod tidy
```
### 5. 运行
```bash
 go run shortener.go
```
出现`Starting server at 0.0.0.0:8888...`说明项目启动成功，可以访问接口了

## GoAccess 实时模式 + Nginx 日志流

### 1) 使用 Nginx 反向代理短链服务
项目提供了示例配置：`deploy/nginx-shortener.conf`。

关键点：
- Nginx 监听 `80`，转发到后端 `127.0.0.1:8888`
- access log 写入 `logs/shortener-access.log`
- 日志格式为 GoAccess 友好格式，包含：IP、时间、请求、状态码、UA、Host、Biz

### 2) 启动 GoAccess 实时看板
项目提供了 PowerShell 脚本：`deploy/run-goaccess-realtime.ps1`

示例：
```powershell
powershell -ExecutionPolicy Bypass -File .\deploy\run-goaccess-realtime.ps1 \
  -LogPath "C:\nginx\logs\shortener-access.log" \
  -Output "C:\nginx\html\goaccess.html" \
  -Port 7890
```

### 3) 查看报表
- 打开：`http://127.0.0.1/goaccess.html`（若 Nginx 托管 html）
- 或直接打开输出文件路径对应网页

说明：
- `--real-time-html` 会在本地启动 websocket 端口（示例为 `7890`）
- 若浏览器页面无法实时刷新，请检查防火墙是否放行该端口

## 参数校验
1. go_zero使用validate标签进行参数校验，支持正则表达式、长度、范围等多种校验方式
 https://pkg.go.dev/github.com/go-playground/validator/v10
```bash
 go get github.com/go-playground/validator/v10
 ```

在api中问结构体体添加validate tag标签，并添加校验规则 validate:"required"表示必填项，validate:"url"表示必须是一个合法的URL

## 缓存版
1. 自己实现缓存，缓存长链接短链接映射表中的数据
2. 使用go-zero的cache功能，使用goctl命令生成cache代码（需要在生成model的命令后面加-c,用来开启缓存）
配置对应的cache.yaml文件
```yaml
Redis:
    Host: 127.0.0.1:6379
    Type: node
    Pass: "123456"
    Db: 0
```
