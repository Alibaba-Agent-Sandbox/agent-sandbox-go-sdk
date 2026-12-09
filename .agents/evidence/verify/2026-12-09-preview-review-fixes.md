# Preview 逐项修复验证

测试日期为 2026-12-09。真实服务使用杭州极速版、独立的临时资源与官方 base 镜像。模板 ID 和实例 ID 在记录中使用占位符。

## 独立的普通模板规格验证

| Template.create 传入的规格 | 创建回执 | 同一 ID 的 get_info | 删除后的独立查询 |
| --- | --- | --- | --- |
| 仅 CPU 2 | HTTP 200，模板 ID `<T1>` | cpu=2，memory_size=2048，ready | 404 TemplateNotFound |
| 仅内存 2048 MB | HTTP 200，模板 ID `<T2>` | cpu=2，memory_size=2048，ready | 404 TemplateNotFound |
| CPU、内存均省略 | HTTP 200，模板 ID `<T3>` | cpu=2，memory_size=2048，ready | 404 TemplateNotFound |

三次调用各取得一个模板 ID。使用本次的唯一标签和名称核对归属，逐个删除后标签查询均为空。返回的 CPU、内存仅代表本次服务的实际取值。此前的历史制品不用于证明本次输入的受理。
