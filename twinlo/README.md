# Twinlo 版 new-api

基于官方 [QuantumNous/new-api](https://github.com/QuantumNous/new-api) 的发布版本，叠加 Twinlo 的修改。本项目沿用官方的 AGPL-3.0 许可证。

改动见各提交；构建方法如下。

构建：在官方镜像的基础上，用本分支源码重新编译 `/new-api` 二进制替换进去（需要 BuildKit，即 `docker buildx`；镜像和依赖源可用 `BUN_IMAGE`、`GO_IMAGE`、`NPM_REGISTRY`、`GOPROXY` 指到镜像站）：

    docker buildx build -f twinlo/Dockerfile \
      --build-arg BASE_IMAGE=calciumion/new-api:v1.0.0-rc.52 \
      -t twinlo/new-api:v1.0.0-rc.52-twinlo.7 .

调试时可加 `--build-arg SKIP_TESTS=1` 跳过测试；`--target web-check` 只检查我们改过的前端文件。

升级官方版本：基于新 tag 建 `twinlo/<tag>` 分支，cherry-pick 本分支里官方还没合并的补丁提交和 `twinlo/` 目录，再改 `VERSION`。
