基于 Go 实现的 BeaconMesh 项目，一款海上航标联控服务，协调灯质、定位、供电、AIS 播发和岸站接管。

服务以本地文件保存事件与快照，通过 JSON API 管理航标运行状态。使用 `go run ./cmd/beaconmesh` 启动，默认监听 `127.0.0.1:21224`，可通过 `BEACONMESH_ADDR` 和 `BEACONMESH_DATA` 覆盖监听地址及数据目录。

离线构建使用 `go build -mod=vendor ./...`。镜像定义位于 `benzhi.Dockerfile`，构建过程只编译服务，不执行测试。
