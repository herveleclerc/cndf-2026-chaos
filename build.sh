docker buildx \
build \
--builder=kube \
--platform=linux/amd64 \
-t alterway/game-controller:1.0.42 \
--push -f Dockerfile .
