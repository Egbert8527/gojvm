// Package classpath 负责管理类文件的搜索路径。
//
// 支持三种路径格式：
//   - 目录路径：直接在目录中查找 .class 文件
//   - JAR/ZIP 文件：从压缩包中读取 .class 文件
//   - 通配符路径：展开目录下所有 .jar 文件（如 /lib/*）
//
// Phase 1 核心任务：
//   - 实现 Entry 接口（目录、JAR、复合路径）
//   - 解析 -cp 参数，构建类路径搜索链
//   - 支持从 rt.jar 等标准库加载 bootstrap 类
package classpath
