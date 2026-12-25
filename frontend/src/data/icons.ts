import type { Component } from 'vue'
import {
  Code,
  Terminal,
  Database,
  Bug,
  Rocket,
  Briefcase,
  Users,
  Server,
  Cpu,
  GitBranch,
  Wrench,
  Shield,
  Laptop,
  Globe,
  Layers,
  Workflow,
  Send,
  Lightbulb,
  BookOpen,
  FileText,
  Bookmark,
  Calendar,
  NotebookPen,
  StickyNote,
  ClipboardList,
  FolderOpen,
  Search,
  GraduationCap,
  Newspaper,
  PenTool,
  ListChecks,
  Archive,
  Clock,
  Inbox,
  ShoppingCart,
  Home,
  Wallet,
  Heart,
  Coffee,
  Plane,
  Phone,
  Utensils,
  Car,
  Dumbbell,
  Music,
  Camera,
  Gift,
  ShoppingBag,
  Pill,
  Sun,
  Moon,
  Flag,
  Bell,
  Tag,
  Star,
  Flame,
  Zap,
  Sparkles,
  Target,
  Award,
  Key,
  Lock,
  Pin,
  AlertTriangle,
  CheckCircle2,
  Compass,
  Hash,
  MessageSquare
} from 'lucide-vue-next'

export type IconGroup = '全部' | '工作' | '笔记' | '生活' | '标记'

export interface IconItem {
  id: string
  label: string
  keywords: string
  group: Exclude<IconGroup, '全部'>
  component: Component
}

export const ICON_GROUPS: IconGroup[] = ['全部', '工作', '笔记', '生活', '标记']

export const ICON_CATALOG: IconItem[] = [
  // 工作 (17)
  { id: 'code', label: '代码', keywords: '代码 开发 研发 编程 code dev', group: '工作', component: Code },
  { id: 'terminal', label: '终端', keywords: '终端 命令 脚本 运维 terminal cli', group: '工作', component: Terminal },
  { id: 'database', label: '数据库', keywords: '数据库 存储 SQL 表结构 database db', group: '工作', component: Database },
  { id: 'bug', label: '缺陷', keywords: '缺陷 Bug 排查 修复 问题 bug', group: '工作', component: Bug },
  { id: 'rocket', label: '上线', keywords: '上线 发布 火箭 部署 交付 rocket release', group: '工作', component: Rocket },
  { id: 'briefcase', label: '办公', keywords: '办公 项目 工作 职场 briefcase work', group: '工作', component: Briefcase },
  { id: 'users', label: '团队', keywords: '会议 团队 沟通 客户 协作 users team', group: '工作', component: Users },
  { id: 'server', label: '服务器', keywords: '服务器 运维 机器 集群 server ops', group: '工作', component: Server },
  { id: 'cpu', label: '芯片', keywords: '性能 算法 硬件 系统 cpu', group: '工作', component: Cpu },
  { id: 'git-branch', label: '分支', keywords: '分支 代码库 版本 合并 git branch', group: '工作', component: GitBranch },
  { id: 'wrench', label: '工具', keywords: '工具 维修 配置 调试 wrench tool', group: '工作', component: Wrench },
  { id: 'shield', label: '安全', keywords: '安全 权限 防护 审核 shield security', group: '工作', component: Shield },
  { id: 'laptop', label: '电脑', keywords: '电脑 远程 办公 设备 laptop', group: '工作', component: Laptop },
  { id: 'globe', label: '网络', keywords: '网络 网站 域名 外部 globe web', group: '工作', component: Globe },
  { id: 'layers', label: '架构', keywords: '架构 设计 模块 分层 layers', group: '工作', component: Layers },
  { id: 'workflow', label: '流程', keywords: '流程 审批 流转 自动化 workflow', group: '工作', component: Workflow },
  { id: 'send', label: '发送', keywords: '邮件 汇报 提交 发送 send', group: '工作', component: Send },

  // 笔记 (17)
  { id: 'lightbulb', label: '灵感', keywords: '灵感 想法 创意 思考 lightbulb idea', group: '笔记', component: Lightbulb },
  { id: 'book-open', label: '阅读', keywords: '学习 阅读 书籍 知识 book read', group: '笔记', component: BookOpen },
  { id: 'file-text', label: '文档', keywords: '文档 笔记 备忘 方案 file doc', group: '笔记', component: FileText },
  { id: 'bookmark', label: '书签', keywords: '收藏 书签 稍后看 bookmark', group: '笔记', component: Bookmark },
  { id: 'calendar', label: '日程', keywords: '日历 排期 计划 日程 calendar', group: '笔记', component: Calendar },
  { id: 'notebook-pen', label: '日记', keywords: '日记 随笔 复盘 写字 notebook', group: '笔记', component: NotebookPen },
  { id: 'sticky-note', label: '便签', keywords: '便签 贴纸 备忘 零碎 note', group: '笔记', component: StickyNote },
  { id: 'clipboard-list', label: '清单', keywords: '清单 待办 任务 检查表 checklist', group: '笔记', component: ClipboardList },
  { id: 'folder-open', label: '资料', keywords: '资料 文件夹 归类 整理 folder', group: '笔记', component: FolderOpen },
  { id: 'search', label: '调研', keywords: '调研 搜索 资料 查找 search', group: '笔记', component: Search },
  { id: 'graduation-cap', label: '课程', keywords: '学习 课程 考试 成长 study', group: '笔记', component: GraduationCap },
  { id: 'newspaper', label: '资讯', keywords: '资讯 新闻 周报 文章 news', group: '笔记', component: Newspaper },
  { id: 'pen-tool', label: '设计', keywords: '设计 画图 原型 创作 design', group: '笔记', component: PenTool },
  { id: 'list-checks', label: '核对', keywords: '核对 验收 进度 清单 checks', group: '笔记', component: ListChecks },
  { id: 'archive', label: '归档', keywords: '归档 存档 历史 收纳 archive', group: '笔记', component: Archive },
  { id: 'clock', label: '时间', keywords: '时间 定时 提醒 倒计时 clock', group: '笔记', component: Clock },
  { id: 'inbox', label: '收集箱', keywords: '收集箱 收件箱 临时 待整理 inbox', group: '笔记', component: Inbox },

  // 生活 (17)
  { id: 'shopping-cart', label: '购物', keywords: '购物 买菜 超市 生活 杂事 快递 cart', group: '生活', component: ShoppingCart },
  { id: 'home', label: '家庭', keywords: '家庭 居家 房子 生活 家务 home', group: '生活', component: Home },
  { id: 'wallet', label: '财务', keywords: '财务 报销 账单 记账 钱 wallet finance', group: '生活', component: Wallet },
  { id: 'heart', label: '健康', keywords: '健康 体检 感情 喜欢 heart health', group: '生活', component: Heart },
  { id: 'coffee', label: '休闲', keywords: '休闲 咖啡 约会 下午茶 coffee', group: '生活', component: Coffee },
  { id: 'plane', label: '出行', keywords: '出差 旅行 机票 行程 plane travel', group: '生活', component: Plane },
  { id: 'phone', label: '联系', keywords: '电话 联系 回电 跟进 phone call', group: '生活', component: Phone },
  { id: 'utensils', label: '美食', keywords: '吃饭 聚餐 美食 餐厅 food', group: '生活', component: Utensils },
  { id: 'car', label: '用车', keywords: '汽车 保养 通勤 停车 car', group: '生活', component: Car },
  { id: 'dumbbell', label: '运动', keywords: '运动 健身 跑步 打卡 fitness', group: '生活', component: Dumbbell },
  { id: 'music', label: '影音', keywords: '音乐 电影 娱乐 听歌 music', group: '生活', component: Music },
  { id: 'camera', label: '摄影', keywords: '拍照 摄影 影像 纪念 camera', group: '生活', component: Camera },
  { id: 'gift', label: '礼物', keywords: '礼物 生日 节日 惊喜 gift', group: '生活', component: Gift },
  { id: 'shopping-bag', label: '采买', keywords: '采买 百货 网购 订单 bag', group: '生活', component: ShoppingBag },
  { id: 'pill', label: '医疗', keywords: '看病 吃药 医疗 医院 pill', group: '生活', component: Pill },
  { id: 'sun', label: '日常', keywords: '日常 白天 习惯 早起 sun', group: '生活', component: Sun },
  { id: 'moon', label: '晚间', keywords: '晚间 睡眠 总结 夜晚 moon', group: '生活', component: Moon },

  // 标记 (17)
  { id: 'flag', label: '重点', keywords: '重点 优先级 里程碑 标记 flag', group: '标记', component: Flag },
  { id: 'bell', label: '提醒', keywords: '提醒 通知 告警 待办 bell', group: '标记', component: Bell },
  { id: 'tag', label: '标签', keywords: '标签 分类 属性 tag', group: '标记', component: Tag },
  { id: 'star', label: '星标', keywords: '星标 重要 精选 目标 star', group: '标记', component: Star },
  { id: 'flame', label: '紧急', keywords: '紧急 火急 热门 加急 flame urgent', group: '标记', component: Flame },
  { id: 'zap', label: '快捷', keywords: '快捷 闪电 马上 立刻 zap fast', group: '标记', component: Zap },
  { id: 'sparkles', label: '亮点', keywords: '亮点 优化 灵感 魔法 sparkles', group: '标记', component: Sparkles },
  { id: 'target', label: '目标', keywords: '目标 OKR 计划 专注 target goal', group: '标记', component: Target },
  { id: 'award', label: '成就', keywords: '成就 奖励 完成 里程碑 award', group: '标记', component: Award },
  { id: 'key', label: '钥匙', keywords: '钥匙 密码 关键 账号 key', group: '标记', component: Key },
  { id: 'lock', label: '私密', keywords: '私密 锁定 重要 保密 lock', group: '标记', component: Lock },
  { id: 'pin', label: '置顶', keywords: '置顶 固定 常用 钉住 pin', group: '标记', component: Pin },
  { id: 'alert-triangle', label: '风险', keywords: '风险 警告 阻塞 注意 alert', group: '标记', component: AlertTriangle },
  { id: 'check-circle', label: '完成', keywords: '完成 验收 搞定 通过 check', group: '标记', component: CheckCircle2 },
  { id: 'compass', label: '方向', keywords: '方向 探索 规划 导航 compass', group: '标记', component: Compass },
  { id: 'hash', label: '话题', keywords: '话题 主题 索引 编号 hash', group: '标记', component: Hash },
  { id: 'message-square', label: '沟通', keywords: '沟通 反馈 讨论 留言 message', group: '标记', component: MessageSquare }
]

const iconMap = new Map<string, Component>(ICON_CATALOG.map((item) => [item.id, item.component]))

export function searchIcons(query: string, group: IconGroup = '全部'): IconItem[] {
  const kw = query.trim().toLowerCase()
  return ICON_CATALOG.filter((item) => {
    const groupOk = group === '全部' || item.group === group
    if (!groupOk) return false
    if (!kw) return true
    return (
      item.id.toLowerCase().includes(kw) ||
      item.label.toLowerCase().includes(kw) ||
      item.keywords.toLowerCase().includes(kw)
    )
  })
}

export function resolveIconComponent(iconId: string): Component {
  return iconMap.get(iconId) ?? Tag
}
