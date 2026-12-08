# Web 开发零基础：12 周学习导航

> 这份路线用 12 周串联 HTML、CSS、JavaScript、浏览器与项目实践。每周只增加少量概念，并通过可访问、可测试的小项目巩固；不把“看完课程”当成已经掌握。

## 学习前的准备

准备现代浏览器、代码编辑器和 Git。无需先买服务器，也无需同时学习多个框架。建立一个学习仓库，每周独立目录保存代码、README、运行截图和复盘；API 密钥、个人信息和真实用户数据不得提交到公开仓库。

每周建议投入 6–8 小时：两次学习、两次编码、一次补测试和一次复盘。遇到报错先读完整信息，定位文件、行号和最近改动，再查文档。

上游课程入口：[Web Dev For Beginners 固定版本](https://github.com/microsoft/Web-Dev-For-Beginners/tree/93b9967af14efd43246c713217dad40d7c27c2f5)与[课程路线图](https://github.com/microsoft/Web-Dev-For-Beginners/blob/93b9967af14efd43246c713217dad40d7c27c2f5/Roadmap.md)。

## 第 1–2 周：HTML、CSS 与开发工具

精选入口：[入门课程](https://github.com/microsoft/Web-Dev-For-Beginners/tree/93b9967af14efd43246c713217dad40d7c27c2f5/1-getting-started-lessons)和 [Git 基础](https://github.com/microsoft/Web-Dev-For-Beginners/tree/93b9967af14efd43246c713217dad40d7c27c2f5/Git-Basics)。

- 用语义化标签搭建个人介绍页，标题层级、导航、正文和页脚关系清楚。
- 为图片写有意义的替代文本，为表单控件配标签，只用键盘完成页面操作。
- 用 Flexbox 或 Grid 完成两栏布局，在窄屏改为单栏，不用固定宽度硬撑。
- 学会浏览器开发者工具中的元素、控制台、网络和设备模拟面板。
- **阶段产出**：一个响应式个人主页；**验收**：无横向溢出、链接可用、对比度可读。

## 第 3–5 周：JavaScript 基础与数据处理

精选入口：[JavaScript 基础](https://github.com/microsoft/Web-Dev-For-Beginners/tree/93b9967af14efd43246c713217dad40d7c27c2f5/2-js-basics)。

- 练习变量、类型、条件、循环、函数和模块，优先写清楚输入与返回值。
- 用数组方法完成筛选、转换和汇总，同时说明是否修改原数组。
- 理解对象引用、复制与相等判断，避免无意间共享可变状态。
- 用 `try...catch` 处理可预期错误，不让空数据导致整页停止渲染。
- 为纯函数写最小测试：普通输入、空数组、重复值和非法参数。
- **阶段产出**：一个支出统计脚本，支持新增记录、分类汇总和格式化输出。

## 第 6–7 周：DOM、事件与 Terrarium 项目

精选入口：[Terrarium 项目](https://github.com/microsoft/Web-Dev-For-Beginners/tree/93b9967af14efd43246c713217dad40d7c27c2f5/3-terrarium)。

- 通过选择器读取元素，用事件委托管理重复元素，避免给每个节点重复绑定。
- 将状态保存在明确的数据结构中，再统一渲染，不让 DOM 成为唯一数据源。
- 实现拖放或点击交互时同时提供键盘可操作的替代方式。
- 将样式、数据和事件逻辑分开，避免一个函数同时负责所有工作。
- **阶段产出**：一个可增删植物的交互页面，刷新前可提示未保存状态。

## 第 8 周：Typing Game 与性能意识

精选入口：[打字游戏](https://github.com/microsoft/Web-Dev-For-Beginners/tree/93b9967af14efd43246c713217dad40d7c27c2f5/4-typing-game)。

完成计时、输入比较、得分和重新开始。重点测试快速连续输入、错误字符、重复点击开始和计时器清理。用性能面板观察长任务，不为微小页面提前做复杂优化。

**验收**：游戏状态转换可解释，结束后不能继续计分，重新开始不会叠加多个计时器。

## 第 9 周：浏览器扩展与数据请求

精选入口：[浏览器扩展](https://github.com/microsoft/Web-Dev-For-Beginners/tree/93b9967af14efd43246c713217dad40d7c27c2f5/5-browser-extension)。

学习扩展清单、权限和内容脚本边界。请求外部数据时处理加载、空结果、限流、超时和错误状态；密钥不写入公开前端代码，也不假设跨域请求一定被允许。

**阶段产出**：一个只申请必要权限的扩展原型，并在 README 写明数据来自哪里、保存在哪里、如何删除。

## 第 10 周：Space Game 与状态管理

精选入口：[太空游戏](https://github.com/microsoft/Web-Dev-For-Beginners/tree/93b9967af14efd43246c713217dad40d7c27c2f5/6-space-game)。

把游戏拆成实体、输入、更新、碰撞和渲染。使用固定或可控时间步，避免不同刷新率直接改变游戏速度。为暂停、结束和重新开始定义状态，及时移除事件监听和不再使用的对象。

**验收**：窗口切换、连续暂停和重新开始不会异常加速；碰撞边界和得分规则有最小测试。

## 第 11 周：Bank App 与完整业务流程

精选入口：[银行项目](https://github.com/microsoft/Web-Dev-For-Beginners/tree/93b9967af14efd43246c713217dad40d7c27c2f5/7-bank-project)。

学习注册、登录、表单校验、路由和交易列表。课程项目用于理解流程，不能直接当作真实金融系统：生产环境还需要服务端鉴权、安全存储、审计、风控和隐私保护。

- 表单错误显示在对应字段旁，成功与失败都有明确反馈。
- 服务端重新验证权限和输入，不能信任隐藏按钮或前端校验。
- 路由切换后检查登录状态，退出时清理敏感状态。
- **阶段产出**：核心流程图和异常路径清单，至少覆盖重复提交和过期会话。

## 第 12 周：作品集、测试与发布

从前面的项目中选一个打磨，不继续堆功能。补齐 README、本地启动命令、演示账号说明、已知限制、来源与许可；检查控制台错误、失效资源、移动端布局和键盘操作。

发布前完成三轮验收：

1. **功能**：核心流程、空状态、错误状态、重复操作和返回路径。
2. **体验**：窄屏、键盘、焦点、图片替代文本和低速网络反馈。
3. **工程**：依赖锁定、环境变量示例、无秘密提交、构建可复现、回滚方式明确。

**毕业标准**：能独立讲解一个项目的页面结构、状态流、数据请求、错误处理和发布过程，并根据一份新需求实现小改动。

## 来源、版本与许可

- 上游项目：[microsoft/Web-Dev-For-Beginners](https://github.com/microsoft/Web-Dev-For-Beginners/tree/93b9967af14efd43246c713217dad40d7c27c2f5)。
- 固定 Commit：`93b9967af14efd43246c713217dad40d7c27c2f5`。
- 上游版权：Copyright (c) Microsoft Corporation。
- 上游许可：[MIT License](https://github.com/microsoft/Web-Dev-For-Beginners/blob/93b9967af14efd43246c713217dad40d7c27c2f5/LICENSE)。

本文依据上游固定版本课程目录重新编写 12 周学习顺序、项目验收和发布清单，不复制课程正文与实现。上游课程和代码遵循 MIT 许可；第三方图片、数据集、API 与外部文章仍需分别核查其使用条款。
