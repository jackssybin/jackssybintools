# 日拱资料馆每日文档更新计划

更新日期：2026-12-05  
状态：**OSSU 首批四篇和 12-05 单本 PDF 已发布；真实微信回复与下载待真机抽测，OSSU 第 5–8 篇仍待确认**

## 1. 目标与发布形式

- 2026-11-05 已手动完成首日测试；从 2026-11-06 开始，每天 10:00（Asia/Shanghai）处理且只处理一篇文档。
- 每篇交付为“公开 HTML 专题 + 可下载 Markdown + PDF + 唯一公众号关键字”，不是上传整个 GitHub ZIP。
- 内容以本站原创中文学习路线、精选导航、术语表、练习和检查清单为主；复制或改编上游内容时遵守对应许可证并保留署名。
- 首轮只执行下面确认的 10 项。队列用完后暂停并提交下一批候选，不自动扩展到未经确认的来源。
- 不重复发布现有的高性价比人生、家常菜谱、命令行、JavaGuide、AI 入门、ML 入门和免费编程书籍专题。

## 2. 首日测试与首轮 10 天待更新列表

| 日期 | 拟发布文档 | 来源与候选许可 | 公众号关键字 | 发布重点 |
| --- | --- | --- | --- | --- |
| 11-05 | 已发布：[日拱资料馆下载指南](https://tools.jackssybin.cn/topics/tools-download-guide/) | 本站原创，无第三方上游依赖 | 下载指南 | HTML、Markdown、PDF、生产关键字路由和下载配置已通过；真机微信回复待用户抽测 |
| 11-06 | 已发布：[系统设计入门：从单体到可扩展架构](https://tools.jackssybin.cn/topics/system-design-roadmap/)（11-20 补发） | [system-design-primer](https://github.com/donnemartin/system-design-primer)，CC BY 4.0 | 系统设计 | 原创学习路线、核心术语、架构演进和面试自测；保留署名 |
| 11-07 | 已发布：[编程面试计算机基础：8 周学习计划](https://tools.jackssybin.cn/topics/coding-interview-roadmap/)（11-20 补发） | [coding-interview-university](https://github.com/jwasham/coding-interview-university)，CC BY-SA 4.0 | 面试计划 | 精选必学主题、每周产出和自测；演绎文档按相同许可共享 |
| 11-08 | 已发布：[技术求职执行手册：简历到 Offer](https://tools.jackssybin.cn/topics/tech-interview-handbook/)（11-20 补发） | [tech-interview-handbook](https://github.com/yangshun/tech-interview-handbook)，MIT | 求职手册 | 简历、算法、行为面试和 Offer 谈判清单，与前一文档错开定位 |
| 11-09 | 已发布：[动手学深度学习：先修知识与学习导航](https://tools.jackssybin.cn/topics/d2l-learning-roadmap/)（11-20 补发） | [d2l-zh](https://github.com/d2l-ai/d2l-zh)，Apache-2.0 | 深度学习 | 数学先修、环境准备、章节顺序和实践导航，不整本复制 |
| 11-10 | 已发布：[JavaScript 算法与数据结构学习路线](https://tools.jackssybin.cn/topics/javascript-algorithms-roadmap/) | [javascript-algorithms](https://github.com/trekhleb/javascript-algorithms)，MIT | JS算法 | 固定 Commit，8 周路线、复杂度、核心结构、经典算法、测试与综合项目 |
| 11-11 | 已发布：[Web 开发零基础：12 周学习导航](https://tools.jackssybin.cn/topics/web-dev-beginners-roadmap/)（11-20 补发） | [Web-Dev-For-Beginners](https://github.com/microsoft/Web-Dev-For-Beginners)，MIT | Web入门 | 按周组织 HTML、CSS、JavaScript 和项目练习，保留课程原始链接 |
| 11-12 | 已发布：[数据科学入门：10 周学习路线](https://tools.jackssybin.cn/topics/data-science-roadmap/)（11-20 补发） | [Data-Science-For-Beginners](https://github.com/microsoft/Data-Science-For-Beginners)，MIT | 数据科学 | 数据分析、可视化和项目生命周期，与现有 ML 入门形成先修关系 |
| 11-13 | 已发布：[从零实现：数据库、Git 与解释器项目导航](https://tools.jackssybin.cn/topics/build-your-own-x-guide/)（11-20 补发） | [build-your-own-x](https://github.com/codecrafters-io/build-your-own-x)，CC0 | 动手项目 | 只做原创项目选择指南和精选链接导航，逐项检查外链可用性 |
| 11-14 | 已发布：[项目驱动编程：分语言实战清单](https://tools.jackssybin.cn/topics/project-based-learning-guide/)（11-20 补发） | [project-based-learning](https://github.com/practical-tutorials/project-based-learning)，MIT | 项目实战 | 按语言和难度筛选项目，补充学习产出，不复制外部教程正文 |
| 11-15 | 已发布：[计算机科学自学路线：阶段与先修图](https://tools.jackssybin.cn/topics/computer-science-roadmap/)（11-20 补发） | [ossu/computer-science](https://github.com/ossu/computer-science)，MIT | 计算机自学 | 原创阶段地图、先修关系和时间预算；外部课程遵守各自规则 |

以上许可证只是候选清单的初步记录，**执行当天必须重新固定 Commit、读取上游许可证并核对正文与代码是否适用同一许可**。导航清单中的外链书籍、课程和文章不自动继承清单许可证；权利不清时只保留本站原创说明和原始链接，不提供离线复制件。

## 3. 每日自动任务执行规则

1. 从本表选择当天且已确认的一项；常规自动运行一次最多发布一个 Slug，漏跑时默认不批量补发。2026-11-20 按用户明确要求补发 9 篇，仍逐篇使用独立清单、备份和验收。
2. 检查本地和生产环境是否已有同名 Slug、标题或公众号关键字；冲突时停止并通知，不自动覆盖。
3. 获取固定 Commit 的上游资料，保存来源 URL、Commit、许可证和必要的署名信息；不抓取或发布权利不明的内容。
4. 编写中文精选文档，更新 `content/topics/manifest.json` 和对应源 Markdown，生成公开 HTML、搜索文本、封面、Markdown 与 PDF。
5. 本地执行专题构建、格式与语法检查、站内链接检查及 PDF 页面抽查；任何关键检查失败，当天不发布。
6. 部署前备份 SQLite；遵守现有运维手册，将所有服务器命令追加到 `linuxOper.md`，不修改 Nginx、Hermes 或其他无关服务。
7. 使用现有专题导入与静态发布流程上线，不直接修改生成目录；发布失败时保留旧版并通知。
8. 发布后检查公开专题、首页/搜索索引、Sitemap、Markdown/PDF 交付配置和公众号关键字路由；不能自动完成的真机微信验证明确标记为待人工抽测。
9. 把发布结果、固定 Commit、许可、公开 URL、文件校验和及验证结果记录到 `dailyUpdateLog.md`，同步更新 `currentTask.md`。
10. 当天成功才将列表项标为已发布；失败保持待处理并说明原因，不通过降低版权、质量或安全标准来凑每日更新。

## 4. 验收与通知口径

- 每日结果只需报告：发布标题、公开 URL、公众号关键字、来源 Commit、许可、验证结果和待人工事项。
- 公开页面可访问不代表真实微信链路已验证；公众号净增粉和网盘拉新效果仍按既有数据口径单独复盘。
- 每日任务不自动购买域名、开发支付会员、修改商业策略或扩大服务器架构。

## 5. 确认方式

首轮队列已于 2026-11-20 全部执行完毕。11-20 没有经确认的新增队列项，因此未擅自扩展来源；下一批候选须先确认再发布。当前调度器中未查到原“日拱资料馆每日文档更新”任务，本轮仅按用户要求手动补发，未擅自重建自动任务。

## 6. 当日新增（2026-11-25）

发布前生产 20 个资源全部为 `published`，首轮队列与历史漏发无待补项。按用户当日要求新增原创《技术网站 SEO 与 GEO 实施清单 v1.0》，资源 ID `21`，Slug `technical-seo-geo-checklist`，公众号口令 `SEO优化`，公开地址为 `https://tools.jackssybin.cn/topics/technical-seo-geo-checklist/`。

本次同步上线资料馆 SEO 基础修复和通用表格构建能力；主站改进仍按 `improvSeoGeo.md` 分阶段执行，不因每日资料任务自动提交主站或修改 Nginx。

## 7. 当日新增（2026-12-01）：OSSU 首批核心组合

用户已确认并发布候选第 1–4 篇，均使用 `ossu/computer-science` 固定 Commit `8f8272b1d378d31494240aa1d667aa6b045c6552`，版本 `2026.12.01`。

| 顺序 | 已发布文档 | 公众号关键字 | 当前状态 |
| --- | --- | --- | --- |
| 1 | [计算机科学入门与核心编程学习路线](https://tools.jackssybin.cn/topics/cs-programming-roadmap/) | 编程基础 | 资源 ID 22，公开页与交付配置已验收 |
| 2 | [计算机数学选课指南：核心数学与进阶数学](https://tools.jackssybin.cn/topics/cs-math-course-guide/) | 计算机数学 | 资源 ID 23，公开页与交付配置已验收 |
| 3 | [计算机系统基础：组成、操作系统与网络](https://tools.jackssybin.cn/topics/cs-systems-foundations/) | 系统基础 | 资源 ID 24，公开页与交付配置已验收 |
| 4 | [OSSU 最终项目：方向选择与作品集验收清单](https://tools.jackssybin.cn/topics/ossu-final-project-guide/) | 毕业项目 | 资源 ID 25，公开页与交付配置已验收 |

本批为确认后的手动组合发布，不代表恢复每日自动调度。下一步先观察四篇访问、口令回复与 Markdown/PDF 交付数据，并完成真机微信抽测；候选第 5–8 篇继续保持未发布，只有再次得到用户确认才进入制作。文件哈希、异常和复验细节见 `dailyUpdateLog.md` 与 `docs/evidence/ossu-core-batch1-20261201/`。

## 8. 2026-12-05 单本 PDF 上传

用户单独要求上传《千门108局》，并在授权追问后明确回复“有授权”。该资料已作为资源 ID `26` 发布，口令 `千门108局`，不属于 OSSU 候选第 5–8 篇，也不代表恢复每日自动更新。授权来源边界、文件哈希、首次回滚和线上复验见 `dailyUpdateLog.md` 与 `docs/evidence/qianmen-upload-20261205/`。
