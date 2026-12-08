# 计算机数学选课指南：核心数学与进阶数学

> 这份指南把 OSSU 的 Core math 与 Advanced math 转成按目标选课的路径。你不需要先把所有数学学完再写程序，也不应把视频播放进度当作数学能力；关键是练习、证明和把概念用于计算机问题。

## 先按目标选择数学主线

高中代数、几何和预备微积分是 OSSU Core CS 的基础假设。先检查是否能处理函数、方程、指数、对数和基本坐标系，再决定从哪门课开始。

| 学习目标 | 优先数学 | 可以暂缓 | 与计算机学习的连接 |
| --- | --- | --- | --- |
| 算法与数据结构 | 离散数学、证明、离散概率和大 O | 数值方法、完整概率课程 | 正确性证明、计数、随机算法和复杂度 |
| 操作系统与体系结构 | 离散数学、布尔逻辑和基础概率 | 高级线性代数 | 状态、并发、缓存和可靠性分析 |
| 机器学习与数据科学 | 微积分、线性代数、概率 | 形式逻辑的完整进阶课 | 优化、向量空间、不确定性和实验解释 |
| 图形学与计算几何 | 线性代数、微积分和离散数学 | 数值方法可在需要时补 | 变换、投影、曲线、几何谓词和算法 |
| 形式化方法与理论 | 离散数学、集合、逻辑和可计算性先修 | 图形学所需的部分几何内容 | 命题、证明、模型和形式语言 |

如果目标是完成完整 OSSU Core CS，微积分与 Mathematics for Computer Science 属于主线；如果只是为当前项目补一个明确先修，可以先学必要章节，再按课程要求回补完整体系。

## 课程入口与先修关系

下表周期和投入来自 OSSU 固定版本，只用于预算。带“—”的项目表示上游没有给出固定周期，不应自行编造。

| 课程 | 参考投入 | 主要先修 | 建议产出 |
| --- | --- | --- | --- |
| [MIT 单变量微积分](https://ocw.mit.edu/courses/mathematics/18-01sc-single-variable-calculus-fall-2010/index.htm) | 可覆盖上游 Calculus 1A/1B/1C 替代路线 | 高中数学 | 求导、积分、级数练习与错因表 |
| [Mathematics for Computer Science](https://ocw.mit.edu/courses/6-042j-mathematics-for-computer-science-fall-2010/) | 13 周，每周 5 小时 | 上游主线要求 Calculus 1C | 证明集、计数与离散概率练习 |
| [Essence of Linear Algebra](https://www.youtube.com/playlist?list=PLZHQObOWTQDPD3MizzM2xVFitgF8hE_ab) | 上游未给固定周期 | 高中数学 | 向量、矩阵和变换的图示笔记 |
| [Linear Algebra](https://ocw.mit.edu/courses/18-06sc-linear-algebra-fall-2011/) | 14 周，每周 12 小时 | 与上线性代数直观课程配合 | 消元、空间、特征值和小型计算实验 |
| [Introduction to Numerical Methods](https://ocw.mit.edu/courses/18-335j-introduction-to-numerical-methods-spring-2019/index.html) | 14 周，每周 12 小时 | Linear Algebra | 误差、稳定性和数值实验报告 |
| [Introduction to Formal Logic](https://forallx.openlogicproject.org/) | 10 周，每周 4–8 小时 | Set Theory | 真值、推理和形式证明练习 |
| Probability（Harvard Stat 110，入口受限） | 15 周，每周 5–10 小时 | 微分与积分 | 条件概率、随机变量和模拟验证 |

上游 Calculus 1A、1B、1C 的单独平台入口和备选方案保留在[Core math 固定课程表](https://github.com/ossu/computer-science/blob/8f8272b1d378d31494240aa1d667aa6b045c6552/README.md#core-math)。选择单变量微积分替代路线时，先核对它覆盖的章节，不重复计算三门课的工作量。

Harvard Stat 110 原始入口及 `stat110.net` 配套站在 2026-12-01 的静态请求和真实浏览器复验中均返回 Access Denied，因此本稿不提供“已验证可用”的概率课直达。可从[Advanced math 固定课程表](https://github.com/ossu/computer-science/blob/8f8272b1d378d31494240aa1d667aa6b045c6552/README.md#advanced-math)核对原始入口和后续恢复情况，或另行选择许可与先修清楚的官方概率课程。

## 四条可执行先修链

### 算法主线

高中数学 → 单变量微积分 → Mathematics for Computer Science → 算法设计与分析。离散数学与算法关系紧密，不要只记结论；每个证明练习都要写清命题、假设、推理步骤和结论。

### 机器学习与数据主线

高中数学 → 微积分与线性代数 → 概率 → 机器学习或数据科学课程。可以配合本站[机器学习实践路线](https://tools.jackssybin.cn/topics/ml-for-beginners-guide/)和[数据科学入门路线](https://tools.jackssybin.cn/topics/data-science-roadmap/)，用小型实验解释公式，但不以调用库代替理解。

### 图形学主线

高中数学 → 线性代数直观与正式课程 → 图形学；需要数值误差或计算几何时再补对应进阶课。学习矩阵时同时画出旋转、缩放、投影的几何意义。

### 理论与形式化主线

高中数学与集合基础 → 形式逻辑和离散数学 → 可计算性、复杂度或其他理论方向。形式逻辑不是算法课的简单前置知识清单，而是一门需要持续练习推理规则的独立课程。

## 每周怎样学才有效

一门主数学课配一门编程或系统课通常比同时推进多门重数学课更容易持续。每个学习块都应留下书面结果，而不是只增加观看时长。

1. 课前用十分钟复述定义和上一节结论，标出不能解释的部分。
2. 练习时先独立尝试，再对照提示；答案看懂后隔一天重做，不复制证明。
3. 为错误分类：概念不清、代数变形、边界遗漏、证明跳跃或计算失误。
4. 用一个程序验证直觉，例如模拟条件概率或展示矩阵变换，同时记录程序不能证明什么。
5. 每 4–6 周做一次混合复测，只保留能独立完成的题目作为进度证据。

## 可以跳过或降载的情形

已有数学课程经历不等于永久掌握。用少量覆盖核心章节的诊断题判断，而不是按学历或工作年限直接跳过。

- 能独立证明基础命题并处理反例，可减少离散数学入门材料的重复投入。
- 能解释矩阵对应的线性变换并完成基本计算，可从线性代数正式课程的薄弱章节开始。
- 概率题只会套公式但无法解释条件与样本空间时，不应跳到高级模型。
- 当前编程课只要求局部知识时，可先补对应章节，但为完整 Core CS 保留后续系统学习计划。

## 阶段验收清单

- 能用自己的话解释定义、定理条件和结论，不只背符号。
- 能独立完成混合练习，并对错误进行可操作的分类。
- 能写出结构完整的证明或反例，不省略关键推理。
- 能把至少一个数学概念用于算法、程序、图形或数据实验。
- 能根据下一门课的公开先修要求决定继续、降载或回补。

## 来源、版本与许可

- 上游项目：[ossu/computer-science 固定版本](https://github.com/ossu/computer-science/tree/8f8272b1d378d31494240aa1d667aa6b045c6552)。
- 课程范围：[Core math](https://github.com/ossu/computer-science/blob/8f8272b1d378d31494240aa1d667aa6b045c6552/README.md#core-math)与[Advanced math](https://github.com/ossu/computer-science/blob/8f8272b1d378d31494240aa1d667aa6b045c6552/README.md#advanced-math)。
- 固定 Commit：`8f8272b1d378d31494240aa1d667aa6b045c6552`。
- 上游版权：Copyright (c) 2015-2023 Open Source Society University；上游采用 [MIT License](https://github.com/ossu/computer-science/blob/8f8272b1d378d31494240aa1d667aa6b045c6552/LICENSE)。

本文依据固定版本重新编写目标选择、先修链、练习方法和验收清单，不复制课程讲义、题目或答案。外部课程、教材和平台分别遵循自己的许可、费用与考核规则。
