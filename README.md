### Go exploration:

##### Topics:
- web apps
- services
- clis

btw:
 make devel_up

TODO:
- improve image spawn
- improve image deletion
- left/right jumping in previev mode
- prompt preservetion
- local translation with gemma

### build llama.cpp on hip
```
HIPCXX="$(hipconfig -l)/clang" HIP_PATH="$(hipconfig -R)" \
    cmake -S . -B build -DGGML_HIP=ON -DGPU_TARGETS=gfx1030 -DCMAKE_BUILD_TYPE=Release \
    && cmake --build build --config Release -- -j 16
```