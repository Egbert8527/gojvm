# Phase 6 — 垃圾回收（进阶可选）

## 背景

垃圾回收是 JVM 最复杂也最有趣的子系统之一。本阶段为 GoJVM 添加一个教学级别的 Mark-Sweep GC，帮助你从底层理解 GC 的工作原理。

> ⚠️ 注意：GoJVM 本身运行在 Go 运行时之上，Go 已经有自己的 GC。本阶段的实现是**教学演示目的**，展示 JVM GC 的逻辑，而非替代 Go 的内存管理。

## 学习收获

- 理解 GC Roots 的概念和识别方式
- 掌握标记（Mark）阶段的可达性分析
- 理解清除（Sweep）阶段的内存回收
- 了解分代假说和分代收集的基本思路

## GC 演进路线

```
版本 1: Stop-The-World Mark-Sweep
  → 最简单，暂停所有线程进行 GC

版本 2: 标记-整理（Mark-Compact）
  → 消除内存碎片

版本 3: 分代收集概念演示
  → Young Gen / Old Gen 划分
  → Minor GC vs Full GC 概念
```

## Mark-Sweep 算法

```
GC Roots（根对象集合）
  ├── 所有线程栈帧中的引用（局部变量 + 操作数栈）
  ├── 所有类的静态字段引用
  └── JNI 全局引用（简化版可忽略）

标记阶段（Mark）:
  for each root in GCRoots:
      mark(root)

  func mark(obj *Object):
      if obj == nil || obj.marked:
          return
      obj.marked = true
      for each ref in obj.fields:
          mark(ref)

清除阶段（Sweep）:
  for each obj in heap:
      if !obj.marked:
          free(obj)      // 回收内存
      else:
          obj.marked = false  // 重置标记位
```

## 核心数据结构

```go
// Heap 管理所有堆对象
type Heap struct {
    objects  []*Object
    size     int
    maxSize  int
    gcCount  int
}

// Object 添加 GC 标记位
type Object struct {
    class   *Class
    fields  Slots
    marked  bool    // GC 标记位
}

// GarbageCollector 垃圾回收器接口
type GarbageCollector interface {
    Collect(roots []*Object)
    Stats() GCStats
}
```

## 触发时机

```go
func (h *Heap) AllocObject(class *Class) *Object {
    if h.shouldGC() {
        h.gc()
    }
    obj := newObject(class)
    h.objects = append(h.objects, obj)
    h.size++
    return obj
}

func (h *Heap) shouldGC() bool {
    return h.size >= h.maxSize  // 简单阈值策略
}
```

## GC 日志格式

```
[GC] #1: before=1024 objects, after=512 objects, freed=512, time=0.5ms
[GC] #2: before=1024 objects, after=256 objects, freed=768, time=0.3ms
```

## 代码位置

```
pkg/gc/
├── doc.go          — 包文档
├── heap.go         — 堆（含 GC 触发逻辑）
├── mark_sweep.go   — Mark-Sweep 实现
├── roots.go        — GC Roots 识别
└── stats.go        — GC 统计信息
```

## 任务清单

- [ ] 为 `Object` 添加 `marked bool` 标记位
- [ ] 实现 GC Roots 扫描（遍历所有线程栈）
- [ ] 实现 `markObject` 深度优先标记
- [ ] 实现 `sweep` 清除未标记对象
- [ ] 在堆分配时添加阈值触发
- [ ] 添加 `-verbose:gc` 日志输出
- [ ] 可选：用 Go `pprof` 验证无内存泄漏

## 参考链接

- [JVM Spec §2.5.3 — Heap](https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-2.html#jvms-2.5.3)
- [Garbage Collection Algorithms](https://gchandbook.org/)
- [Go pprof 使用指南](https://pkg.go.dev/net/http/pprof)
