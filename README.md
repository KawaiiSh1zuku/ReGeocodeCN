# ReverseGeocode_China_Go

[ReverseGeocode_China](https://github.com/hankhorse/ReverseGeocode_China) 的 Go 重写版，本地离线逆地理编码服务，兼容原项目的数据准备方式：

- 行政区数据继续使用 `jetgeo` 的 `geodata` 目录
- 乡镇/街道最近点数据继续使用 `CN.txt`
- 接口继续提供 `POST /localGeo/getGeo`

## 功能

- 支持单点请求
- 支持数组批量请求
- 支持 `{ "points": [...] }` 包装请求
- 支持 `wgs84/gcj02/bd09` 输入与数据坐标系转换
- 行政区定位到 `province/city/district`
- 通过 Geonames `CN.txt` 最近点补充街道/乡镇名称

## 目录

```text
ReverseGeocode_China_Go
├── application.yml
├── cmd/server
├── internal
└── testdata
```

## 数据准备

1. 获取`geodata`：https://github.com/linG5821/jetgeo/tree/main/data，解压 `geodata` 到一个目录，结构保持为：

```text
geodata
├── province
├── city
└── district
```

2. 获取`CN.rar`：https://download.geonames.org/export/dump/，解压 `CN.rar` 得到 `CN.txt`

3. 修改 [application.yml](E:/Projects/Go-GoLand/ReGeocode/ReverseGeocode_China_Go/application.yml)：

```yaml
server:
  port: 5555

jetgeo:
  level: district
  geo-data-parent-path: D:\path\to\geodata
  geo-data-country-path: D:\path\to\CN.txt
  coordinate:
    input-system: wgs84
    data-system: wgs84
```

## 编译

```powershell
$env:GOTELEMETRY='off'
go mod tidy
go build -buildvcs=false ./cmd/server
```

## 请求示例

单点：

```json
{
  "lng": "116.56183",
  "lat": "35.320279"
}
```

批量：

```json
[
  { "lng": "116.56183", "lat": "35.320279" },
  { "lng": "116.404", "lat": "39.915" }
]
```

包装对象：

```json
{
  "points": [
    { "lng": "116.56183", "lat": "35.320279" },
    { "lng": "116.404", "lat": "39.915" }
  ]
}
```

## 说明

- 行政区多边形命名规则沿用 `jetgeo`：
  - `province_{adcode}_{name}.json`
  - `city_{parentAdcode}_{adcode}_{name}.json`
  - `district_{parentAdcode}_{adcode}_{name}.json`
- 当前实现使用经纬度平面点在多边形判断，不依赖 Java 版的 S2 索引。
