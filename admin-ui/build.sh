docker buildx \
build \
--builder=kube \
--platform=linux/amd64 \
-t alterway/cndf-2026-admin-ui:1.0.5 \
--push -f Dockerfile .
