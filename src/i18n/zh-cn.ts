import type { Messages } from './message-types';

const zhCNMessages: Messages = {
  site: {
    name: '墨绿B.G.',
    title: '墨绿B.G. 的个人网站',
    description:
      '墨绿B.G. 的个人网站与笔记，文章会从飞书知识库同步整理后发布。',
    profileGreeting: '你好！我是墨绿B.G.👋',
    profileBio:
      '现为复旦大学 CodeWisdom 实验室硕士研究生，研究方向涵盖 AI Agent 与 UI 视觉缺陷检测。专注于现代 Web 开发与 AI 工程化落地，擅长复杂系统架构设计与工程治理。曾于字节跳动参与企业级系统开发与架构优化，现于 Oriole 工作室开发 AI Native 教育平台 WisePen。未来将持续深耕软件工程与大模型 Agent 领域，致力于打造可靠、可演进的智能软件系统。',
    profileFacts: ['🇨🇳 台湾桃园 ＆ 🇨🇳 上海杨浦'],
    homeSkillsTitle: '我使用过的工具',
    homeServicesTitle: '我最近在做的事',
    homeServicesDescription:
      '目前的重心是在完成学业与实习工作的同时，持续学习 AI Agent 相关技术，也参与一些开源社区的贡献与交流。',
    homeServicesCardTitle: '一起合作吧！',
    homeServicesCardDescription:
      '我目前接受合作与开发项目，欢迎通过电子邮件联系我，一起看看我们可以如何合作。',
    aboutPageDescription: '认识我，看看我的经历与成长轨迹。',
    contactPageDescription: '想聊聊、合作交流，都可以从这里找到我。',
    bookCallTitle: '预约飞书会议',
    bookCallDescription:
      '如果你想和我交流合作、聊聊技术或讨论项目，可以通过飞书会议预约时间。',
    bookCallDuration: 'UTC+8 每日 14:00 - 21:00',
    bookCallTool: '飞书会议',
    contactResponseTime: '半天之内',
    navGroupLabels: {
      apps: '工具',
      theme: '主题',
      language: '语言',
    },
  },
  nav: {
    home: '首页',
    dashboard: '仪表板',
    projects: '作品',
    blog: '博客',
    learn: '学习笔记',
    about: '关于',
    contact: '联系',
    guestbook: '留言板',
    playground: 'JS Playground',
    email: '电子邮件',
    github: 'GitHub',
  },
  pages: {
    aboutTitle: '关于',
    contactTitle: '联系',
    blogTitle: '博客',
    dashboardTitle: '仪表板',
    guestbookTitle: '留言板',
    guestbookDescription: '随意留下一句问候，或是你的想法。',
    learnTitle: '学习笔记',
    learnDescription: '沿途积累的笔记、研究思考与不定期更新的主题。',
    projectsTitle: '作品',
    projectsDescription: '那些动手实践的项目、实验与持续经营的作品。',
    playgroundTitle: 'JavaScript Playground',
    playgroundDescription: '一处简单的 JS 实验空间，随手写代码、看结果',
    notFoundDescription: '这个页面不存在，或者已经被移除。',
  },
  common: {
    copyCode: '复制代码',
    codeCopied: '已复制',
    loading: '加载中',
    loadingEllipsis: '加载中...',
    noData: '暂无数据',
    back: '返回',
    searchArticles: '搜索文章',
    viewDetails: '查看内容',
    hideDetails: '收起内容',
    present: '至今',
  },
  locale: {
    switcherAriaLabel: '切换语言',
    options: {
      'zh-TW': { label: '🇨🇳 繁體中文', shortLabel: '繁中' },
      'zh-CN': { label: '🇨🇳 简体中文', shortLabel: '简中' },
      en: { label: '🇺🇸 English', shortLabel: 'EN' },
    },
  },
  theme: {
    toggleLabel: '切换主题',
    light: '浅色模式',
    dark: '深色模式',
    switchToLight: '切换为浅色模式',
    switchToDark: '切换为深色模式',
  },
  home: {
    contactButton: '前往联系页',
    viewAllArticles: '查看全部文章',
  },
  about: {
    tabs: {
      story: '介绍',
      resume: '简历',
      career: '经历',
      education: '教育',
    },
    storyHtml: `
<p>你好！感谢你来到我的个人网站。</p>
<p>我是墨绿B.G.，目前在复旦大学 CodeWisdom 实验室攻读硕士学位。我的研究与实践重心围绕软件工程方法论与复杂系统构建展开，研究方向涵盖 AI Agent 的上下文管理与长期记忆，以及运用视觉模型检测与定位用户界面中的缺陷。</p>
<p>我专注于现代 Web 全栈开发与 AI 工程化落地，擅长复杂系统的架构设计与工程治理。</p>
<p>我从 React、Next.js 等现代 Web 技术出发，逐步建立前端工程化思维，并将技术视野拓展至整个 Web 技术栈。我重视数据流设计、模块边界划分与系统可维护性，习惯以结构化抽象与长期演进的思路来构建与治理系统。当某项框架或系统设计引起我的兴趣时，我也会进一步探究背后的设计原理、技术取舍与底层实现。</p>
<p>在 AI 工程方面，我持续探索大模型应用与 Agent 系统的工程化落地，尝试将模型能力与实际系统进行结构化整合，并在通信架构、多协议设计、工具封装与模型驱动的任务执行上积累了实践经验。</p>
<p>在华中师范大学就读软件工程期间，我通过竞赛、校内技术团队与企业实习不断锻炼工程能力，曾在字节跳动飞书、抖音生活服务部门参与复杂业务系统的开发、架构优化与工程提效工作，积累了企业级系统的设计与治理经验。</p>
<p>目前，我也在复旦大学 Oriole 工作室参与 WisePen 的开发，与团队共同打造面向高校教学、学习与研究的 AI 原生（AI Native）教育平台。</p>
<p>我始终重视高效沟通与团队协作，乐于在工程实践中持续学习、解决复杂问题，也不断尝试将成熟的工程思想与新兴 AI 技术相结合。</p>
<p>未来我希望持续深耕软件工程与智能系统的交叉领域，专注研究大模型驱动下复杂软件系统的构建方法与工程范式，期待能与更多优秀的人一同交流、合作，做出真正有价值的系统与产品。</p>
`,
    education: {
      empty: '暂未提供教育资料',
      items: [
        {
          school: '复旦大学（FDU）',
          major: '计算与智能创新学院 · 计算机科学与技术',
          logo: '/images/fudan.png',
          location: '',
          degree: '硕士研究生',
          start_year: 2026,
          end_year: null,
          link: 'https://www.fudan.edu.cn/',
          highlights: {
            组织经历: [
              { text: '复旦大学 CodeWisdom 实验室成员' },
              { text: '复旦大学 Oriole 工作室成员' },
            ],
          },
        },
        {
          school: '华中师范大学（CCNU）',
          major: '计算机学院 · 软件工程',
          logo: '/api/logo?key=ccnu',
          location: '',
          degree: '本科',
          start_year: 2022,
          end_year: 2026,
          link: 'https://www.ccnu.edu.cn/',
          highlights: {
            组织经历: [
              { text: '华中师范大学木犀团队前端组成员' },
              { text: 'i 华大网络文化工作室网络技术部门部长' },
            ],
            奖学金: [
              { text: '2024 年港澳台学生奖学金一等奖' },
              { text: '2025 年港澳台学生奖学金二等奖' },
            ],
            竞赛荣誉: [
              {
                text: '第十五届全国大学生电子商务“创新、创意及创业”挑战赛',
                award: '国赛二等奖',
              },
              {
                text: '第十七届中国大学生计算机设计大赛大数据赛道',
                award: '国赛二等奖',
              },
              {
                text: '第十七届中国大学生计算机设计大赛人工智能赛道',
                award: '国赛三等奖',
              },
              {
                text: '第十八届中国大学生计算机设计大赛软件赛道',
                award: '中南赛区一等奖',
              },
              {
                text: '湖北省第十三届“挑战杯”大学生创业计划竞赛',
                award: '省赛铜奖',
              },
            ],
          },
        },
      ],
    },
    career: {
      empty: '暂未提供经历资料',
      items: [
        {
          position: '前端开发实习生',
          company: '兴业证券（XYZQ）',
          company_legal_name: '金融科技部门',
          logo: '/api/logo?key=xyzq',
          location: '',
          location_type: '',
          type: '实习',
          start_date: '2024-07-01',
          end_date: '2024-08-31',
          industry: '',
          link: 'https://www.xyzq.com.cn/',
          responsibilities: {
            优理宝:
              '参与鸿蒙版个人主页与基金专栏的 H5 开发，优化数据滚动加载，并通过 DSBridge 接入原生应用功能。',
            'DSBridge 测试平台':
              '使用 jQuery 重构内部 H5 测试页面，优化页面滚动、定位与组件扩展性，支持 Web 与原生应用之间的通信测试。',
          },
        },
        {
          position: '前端开发实习生',
          company: '字节跳动（ByteDance）',
          company_legal_name: '飞书主端工程部门',
          logo: 'BYTEDANCE_LOGO',
          location: '',
          location_type: '',
          type: '实习',
          start_date: '2024-08-01',
          end_date: '2025-10-31',
          industry: '',
          link: 'https://www.bytedance.com/zh/',
          responsibilities: {
            'Lark IM':
              '参与消息渲染与样式体系治理，统一多种消息类型的布局规则，重构消息数据流，并建立渲染性能监测机制。',
            'Lark Ask':
              '梳理知识问答的首屏请求链路与接口依赖，分析性能瓶颈，支持邮件等新知识来源与文件类型的接入。',
            'Universe Design':
              '参与组件库维护与 React 18 升级，解决组件白屏与图片预览定位问题，设计并实现可复用的 Lottie 动画组件。',
            飞书效率先锋大赛:
              '参与 MyAI 2.0 与网页导盲犬两款 AI 应用的原型开发，负责 MCP 多协议通信架构设计与实现，以及浏览器自动化工具的封装与整合。',
          },
        },
        {
          position: '前端开发实习生',
          company: '字节跳动（ByteDance）',
          company_legal_name: '抖音生活服务商品基础部门',
          logo: 'BYTEDANCE_LOGO',
          location: '',
          location_type: '',
          type: '实习',
          start_date: '2025-11-01',
          end_date: '2026-01-31',
          industry: '',
          link: 'https://www.bytedance.com/zh/',
          responsibilities: {
            抖音来客:
              '参与商品发布流程简化、快捷入菜及随心团等业务迭代，优化商家的商品发布与操作体验。',
            'A+模版平台':
              '推动酒旅商品预约方式的配置化改造，实现商品价格与售卖规则的跨字段联动校验。',
            'tobias 仓库':
              '涵盖抖音来客 Web、App、小程序等应用，优化打包策略与依赖管理，开发 IDL 自动化裁剪工具，降低产物体积与首屏加载成本。',
            'Formily 表单提效插件':
              '设计并开发浏览器插件，支持表单数据读写、历史数据回填、团队数据共享与 AI 辅助填充。',
          },
        },
      ],
    },
    resume: {
      empty: '暂未提供简历链接',
      view: '查看简历',
      pdfTitle: '简历 PDF',
    },
  },
  contact: {
    socialTitle: '社群与联系方式',
    scheduleTitle: '预约交流',
    messageTitle: '或直接给我留言',
    noScheduleLink: '暂未提供预约链接',
    averageResponseTime: '平均回复时间：',
    form: {
      namePlaceholder: '姓名*',
      emailPlaceholder: '电子邮件*',
      messagePlaceholder: '消息内容*',
      send: '发送消息',
      sending: '发送中...',
      success: '消息已发送！',
      failed: '消息发送失败，请稍后再试。',
      invalid: '请先完成必填字段。',
      required: {
        name: '姓名为必填项',
        email: '电子邮件为必填项',
        message: '消息内容为必填项',
      },
    },
  },
  blog: {
    tocLabel: '文章目录',
    tocTitle: '章节目录',
    comments: '评论',
    latestArticles: '最新文章',
    featuredArticle: '精选文章',
    previousFeatured: '上一则精选',
    nextFeatured: '下一则精选',
    searchKeyword: '搜索关键词：',
    loadingFailed: '文章加载失败',
    noMatchingPosts: '当前没有符合条件的文章。',
    tags: '标签',
    publishedAt: '发布于',
    updatedAt: '更新于',
    readingTime: '阅读时间',
    minutesRead: '分钟阅读',
  },
  dashboard: {
    pageDescription: '开发足迹、代码活跃记录与贡献统计。',
    weeklyStats: '每周统计',
    weeklyStatsDescription: '最近 7 天的编码活跃统计。',
    source: '来源：',
    lastUpdated: '最近更新：',
    wakatimeUnavailable: '暂时无法获取 WakaTime 统计数据。',
    wakatimeNotConfigured:
      '尚未配置 WakaTime OAuth token，暂时无法显示编码统计。',
    githubContributions: 'GitHub 贡献',
    githubDescription: '这里整理我过去一年的 GitHub 贡献记录。',
    githubUnavailable: '暂时无法获取 GitHub 贡献数据。',
    githubNotConfigured: '尚未配置 GitHub 读取 Token，暂时无法显示贡献热力图。',
  },
  guestbook: {
    widgetTitle: '留言板',
    empty: '目前还没有留言，欢迎留下第一条消息。',
    pageAuthPrompt: '请先登录后再开始留言，你的资料只会用于识别留言身份。',
    widgetUnavailable: '留言功能尚未配置。',
    pageUnavailable: '留言板尚未配置 Firebase 连接，之后补上后即可正常使用。',
    inputPlaceholder: '输入留言...',
    hideAction: '隐藏留言',
    deleteAction: '删除留言',
    loadMore: '加载更早留言',
    loadingMore: '正在加载更早留言...',
    sendFailed: '当前无法发送留言，请稍后再试。',
    deleteFailed: '当前无法删除留言，请稍后再试。',
    moderationFailed: '当前无法更新留言状态，请稍后再试。',
    signInWithGoogle: '使用 Google 登录',
    signInWithGithub: '使用 GitHub 登录',
    checkingAuth: '正在检查登录状态...',
    authNotConfigured: 'Firebase Auth 尚未配置完成。',
    loggedInAs: '当前登录为',
    signOut: '登出',
    authorBadge: '站长',
    authErrors: {
      operationNotAllowed: '这个登录方式尚未在 Firebase Console 启用。',
      configurationNotFound: 'Firebase Auth 尚未完成这个登录方式的配置。',
      unauthorizedDomain: '当前域名尚未加入 Firebase Auth 的授权域名列表。',
      popupBlocked: '登录弹窗被浏览器拦截，请允许弹窗后重试。',
      popupClosed: '登录流程已取消。',
      accountExistsWithDifferentCredential:
        '这个邮箱当前仍被 Firebase 视为单一账号模式，请确认 Console 的设置已保存并生效。',
      fallback: '登录失败，请稍后再试。',
      fallbackWithCode: '登录失败：{{code}}',
    },
  },
  commandPalette: {
    placeholders: ['搜索或提问任何内容...', '随时按下 Cmd + K 打开命令面板'],
    groups: {
      articles: '文章',
      pages: '页面',
      socials: '社交',
      externalLinks: '外部链接',
      appearance: '外观',
    },
    typeLabels: { Pages: '页面', Link: '外链' },
    currentPage: '你在这里',
    noResultIntro: '这个网站内找不到与',
    noResultOutro: '相关的结果。',
    noResultSuggestion: '试试更短的关键词，或改用技术名称搜索。',
    askAiAssistant: '询问 AI 助手',
    findInGoogle: '去 Google 搜索',
    closeWindowHint: '按下 `ESC` 关闭窗口',
    aiProcessing: 'AI 正在处理中...',
    aiFallback: {
      title: '糟糕，AI 好像迷路了。',
      body: '看起来 AI 临时跑去混乱之境度假了，晚点再试一次吧。',
      retry: '请稍后再试。',
    },
  },
  projects: {
    featured: 'Featured',
    viewProject: 'View Project',
    noData: 'No Data',
  },
  learn: {
    empty: '暂未提供学习笔记',
    newLabel: 'New',
    viewLessons: 'View Lessons',
    lessonSingular: 'Lesson',
    lessonPlural: 'Lessons',
  },
};

export default zhCNMessages;
