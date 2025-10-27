# emurv

一个简单的 RISC-V 模拟器参考 [KSCO老师带你手搓RISC-V高性能模拟器](https://www.bilibili.com/video/BV1uY4y1D7bJ)。

既不高性能也没有 JIT，完成了1-7课，还剩下第8课未完成，因为第6或7课的实现有些问题(可能是解释器模块哪个指令出错了)。但是多少可以运行，如果有时间会修的，现在先这样吧

添加了课中提到的小例子

```
% riscv64-unknown-elf-gcc playground/prime.c -o prime
% go run ./sec7 prime
7919
% riscv64-unknown-elf-gcc playground/hello.c -o hello
% go run ./sec7 hello
Hello, World!
% go run ./sec7 playground/lua -v
Lua 4.0.1  Copyright (C) 1994-2000 TeCGraf, PUC-Rio
```


