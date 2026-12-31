# New API 定制版维护

定制分支为 [fshen](https://github.com/FSHEN1999/new-api/tree/fshen)。main 保留上游代码。GitHub 的 Sync fork 只同步对应分支，不能替代下面的版本合并。

## 修改模型广场

编辑 [display-units.json](web/src/features/pricing/display-units.json)，键为精确模型名。单价和倍率来自原有定价接口。这里不改变扣费。

- second 适用于后台固定单价且任务插件已经乘以秒数的视频模型。
- audio_second 适用于每秒返回一个输出音频 Token 的适配器，要求公式为 tier("base", ao * 系数)。单价按系数除以一百万计算。
- request 适用于固定价格的按次模型。
- 公式不符合预期或存在多插件定价时保留官方展示。删除映射也会恢复官方展示。

## 合并指定官方版本

首次使用完整克隆，避免浅克隆缺少公共历史。用目标版本替换示例中的版本号。

```sh
git clone -b fshen git@github.com:FSHEN1999/new-api.git
cd new-api
git pull --ff-only origin fshen
./scripts/fshen-upgrade.sh v1.0.0-rc.53
git diff --cached --stat
git diff --cached -- .github/workflows Dockerfile web/src/features/pricing
```

如有冲突，核对源码并解决冲突，写入实际标签到 FSHEN_BASE 并暂存。取消合并用 git merge --abort。核对 Bun 版本与上游 Dockerfile 是否一致，检查上游迁移说明和工作流。确认合并结果后执行以下命令。

```sh
(cd web && bun install --frozen-lockfile && bun check -b && bun run test src/features/pricing && bun run build)
git commit -m "Merge upstream $(cat FSHEN_BASE) into fshen"
git push origin fshen
```

## 发布与回滚

[Actions](https://github.com/FSHEN1999/new-api/actions) 对每次 fshen 推送执行检查、构建及独立容器启动测试，通过后发布 ghcr.io/fshen1999/new-api-fshen:sha-完整提交号。无需向 GitHub 提供服务器凭据。不要向 Fork 推送上游标签，以免触发官方发布工作流。

如果无法直接拉取镜像，可从对应 Actions 运行页下载 30 天内的 new-api-linux-amd64 归档。在部署机解压后执行 `sha256sum -c new-api.tar.gz.sha256 && docker load -i new-api.tar.gz`，使用载入的完整镜像标签，并避免强制拉取。

部署与构建分开。若包私有，拉取端需要有读取该包的权限。先备份数据库、挂载目录和原有部署配置，记录旧镜像摘要。只更新应用服务的镜像并保留原环境和依赖。验证 /api/status、模型广场卡片、表格、筛选和详情，再移除旧版本的计费单位静态文件覆盖。保留其他 Nginx 定制。若数据库迁移不兼容，回滚前一并还原对应备份。向用户提供对应版本的源码链接并保留原项目许可和署名。

## rc.53 线上旧包的价格显示补丁

定制镜像使用上面的源码映射。仅当旧镜像仍通过 Nginx 覆盖 77952 和 8279 两个定价分包时，才需要下面的缓存兼容补丁。浏览器可能缓存旧分包七天，入口和分包需同时更换 URL。

```sh
python3 scripts/fshen-pricing/prepare.py index.b8a8158928.js studio-v2/services staged
```

脚本读取原始 New API 入口和未打补丁的 Studio 服务页，在新目录生成三个文件。已更新的 Studio 不需要重复执行。版本不匹配时先对照新源码检查，避免覆盖其他更新。

- New API 将生成的带 av1 后缀的入口放到 docs-site/patched/static/js/。保留原有两个定价分包的覆盖规则。在原有 nginx.conf 的副本上应用 [nginx.patch](scripts/fshen-pricing/nginx.patch)，检查差异及 nginx -t 后再加载。更新到包含源码映射的镜像时移除旧入口覆盖和对应分包规则。
- Studio 先部署生成的 index.js，再部署配套的 index.html。音频选择器从模型广场读取基础价和分组价，取价失败时仅显示按秒计费。歌曲仍按次显示。
- 验收时用新页面检查模型卡片和详情。示例公式 `tier("base", ao * 26400)` 在倍率 260 下应显示基础价 0.0264/秒、分组价 6.864/秒。补丁不修改服务器计费配置。回滚时恢复备份的 Nginx 配置和 Studio 文件对。
