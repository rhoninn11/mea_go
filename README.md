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
- local translation on cpu with llama.cpp
##### build llama.cpp on hip
```
HIPCXX="$(hipconfig -l)/clang" HIP_PATH="$(hipconfig -R)" \
    cmake -S . -B build -DGGML_HIP=ON -DGPU_TARGETS=gfx1201 -DCMAKE_BUILD_TYPE=Release \
    && cmake --build build --config Release -- -j 16
```

- run qween-image - find way to start comfy with args eg. -cache-none


