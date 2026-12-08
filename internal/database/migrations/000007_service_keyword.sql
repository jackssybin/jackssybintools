INSERT INTO wechat_reply_rules(keyword, rule_type, reply_text, status, created_at, updated_at)
SELECT '合作', 'static', '服务说明与需求准备清单：https://jackssybin.cn/services/\n请发送：①工具或工作流；②系统与硬件；③当前问题或期望结果；④时间要求；⑤是否接受付费范围。不提供无限免费远程支持，不承诺播放量或经营收益。', 'active', '2026-11-22T00:00:00Z', '2026-11-22T00:00:00Z'
WHERE NOT EXISTS (SELECT 1 FROM resources WHERE resource_keyword = '合作' COLLATE NOCASE)
ON CONFLICT(keyword) DO NOTHING;

UPDATE system_settings
SET value = '欢迎关注「日拱一卒」。回复「AI视频」获取开源 AI 视频工具选型表，回复「合作」查看部署、排错与二开服务；从资料网站来时，也可以发送网页上的 6 位配对码。资料会注明核查类型、版本与来源。', updated_at = '2026-11-22T00:00:00Z'
WHERE key = 'wechat.welcome'
AND value = '欢迎关注「日拱一卒」。如果你从资料网站来，请发送网页上的 6 位数字码；也可以在资源页查看并发送资料口令，例如“生活”。';
