import type { Messages } from './message-types';

const zhTWMessages: Messages = {
  site: {
    name: '墨綠B.G.',
    title: '墨綠B.G. 的個人網站',
    description:
      '墨綠B.G. 的個人網站與筆記，文章會從飛書知識庫同步整理後發佈。',
    profileGreeting: '你好！我是墨綠B.G.👋',
    profileBio:
      '現為復旦大學 CodeWisdom 實驗室碩士研究生，研究方向涵蓋 AI Agent 與 UI 視覺缺陷偵測。專注於現代 Web 開發與 AI 工程化落地，擅長複雜系統架構設計與工程治理。曾於字節跳動參與企業級系統開發與架構優化，現於 Oriole 工作室開發 AI Native 教育平台 WisePen。未來將持續深耕軟體工程與大模型 Agent 領域，致力於打造可靠、可演進的智慧軟體系統。',
    profileFacts: ['🇹🇼 台灣桃園 ＆ 🇨🇳 上海楊浦'],
    homeSkillsTitle: '我使用過的工具',
    homeServicesTitle: '我最近在做的事',
    homeServicesDescription:
      '目前的重心是在完成學業與實習工作的同時，持續學習 AI Agent 相關技術，也參與一些開源社區的貢獻與交流。',
    homeServicesCardTitle: '一起合作吧！',
    homeServicesCardDescription:
      '我目前接受合作與開發項目，歡迎透過電子郵件與我聯繫，一起看看我們可以如何合作。',
    aboutPageDescription: '認識我，看我的經歷與成長軌跡。',
    contactPageDescription: '想聊聊、合作交流，都可以從這裡找到我。',
    bookCallTitle: '預約飛書會議',
    bookCallDescription:
      '如果你想和我交流合作、聊聊技術或討論項目，之後可以透過飛書會議預約時間。',
    bookCallDuration: 'UTC+8 每日 14:00 - 21:00',
    bookCallTool: '飛書會議',
    contactResponseTime: '半天之內',
    navGroupLabels: {
      apps: '工具',
      theme: '主題',
      language: '語言',
    },
  },
  nav: {
    home: '首頁',
    dashboard: '儀表板',
    projects: '作品',
    blog: '部落格',
    learn: '學習筆記',
    about: '關於',
    contact: '聯絡',
    guestbook: '留言板',
    playground: 'JS Playground',
    email: '電子郵件',
    github: 'GitHub',
  },
  pages: {
    aboutTitle: '關於',
    contactTitle: '聯絡',
    blogTitle: '部落格',
    dashboardTitle: '儀表板',
    guestbookTitle: '留言板',
    guestbookDescription: '隨意留下一句問候，或是你的想法。',
    learnTitle: '學習筆記',
    learnDescription: '沿途累積的筆記、研究思考與不定期更新的主題。',
    projectsTitle: '作品',
    projectsDescription: '那些動手實作的專案、實驗與持續經營的作品。',
    playgroundTitle: 'JavaScript Playground',
    playgroundDescription: '一處簡單的 JS 實驗空間，隨手寫程式、看結果',
    notFoundDescription: '這個頁面不存在，或是已經被移除。',
  },
  common: {
    copyCode: '複製程式碼',
    codeCopied: '已複製',
    loading: '載入中',
    loadingEllipsis: '載入中...',
    noData: '目前沒有資料',
    back: '返回',
    searchArticles: '搜尋文章',
    viewDetails: '查看內容',
    hideDetails: '收起內容',
    present: '至今',
  },
  locale: {
    switcherAriaLabel: '切換語言',
    options: {
      'zh-TW': { label: '🇹🇼 繁體中文', shortLabel: '繁中' },
      'zh-CN': { label: '🇨🇳 简体中文', shortLabel: '简中' },
      en: { label: '🇺🇸 English', shortLabel: 'EN' },
    },
  },
  theme: {
    toggleLabel: '切換主題',
    light: '淺色模式',
    dark: '深色模式',
    switchToLight: '切換為淺色模式',
    switchToDark: '切換為深色模式',
  },
  home: {
    contactButton: '前往聯絡頁',
    viewAllArticles: '查看全部文章',
  },
  about: {
    tabs: {
      story: '介紹',
      resume: '履歷',
      career: '經歷',
      education: '教育',
    },
    storyHtml: `
<p>你好！感謝你來到我的個人網站。</p>
<p>我是墨綠B.G.，目前在復旦大學 CodeWisdom 實驗室攻讀碩士學位。我的研究與實踐重心圍繞軟體工程方法論與複雜系統構建展開，研究方向涵蓋 AI Agent 的上下文管理與長期記憶，以及運用視覺模型偵測與定位使用者介面中的缺陷。</p>
<p>我專注於現代 Web 全端開發與 AI 工程化落地，擅長複雜系統的架構設計與工程治理。</p>
<p>我從 React、Next.js 等現代 Web 技術出發，逐步建立前端工程化思維，並將技術視野拓展至整個 Web 技術棧。我重視資料流設計、模組邊界劃分與系統可維護性，習慣以結構化抽象與長期演進的思路來構建與治理系統。當某項框架或系統設計引起我的興趣時，我也會進一步探究背後的設計原理、技術取捨與底層實作。</p>
<p>在 AI 工程方面，我持續探索大模型應用與 Agent 系統的工程化落地，嘗試將模型能力與實際系統進行結構化整合，並在通訊架構、多協議設計、工具封裝與模型驅動的任務執行上累積了實踐經驗。</p>
<p>在華中師範大學就讀軟體工程期間，我透過競賽、校內技術團隊與企業實習不斷鍛鍊工程能力，曾在字節跳動飛書、抖音生活服務部門參與複雜業務系統的開發、架構優化與工程提效工作，累積了企業級系統的設計與治理經驗。</p>
<p>目前，我也在復旦大學 Oriole 工作室參與 WisePen 的開發，與團隊共同打造面向高校教學、學習與研究的 AI 原生（AI Native）教育平台。</p>
<p>我始終重視高效溝通與團隊協作，樂於在工程實踐中持續學習、解決複雜問題，也不斷嘗試將成熟的工程思想與新興 AI 技術相結合。</p>
<p>未來我希望持續深耕軟體工程與智慧系統的交叉領域，專注研究大模型驅動下複雜軟體系統的構建方法與工程範式，期待能與更多優秀的人一同交流、合作，做出真正有價值的系統與產品。</p>
`,
    education: {
      empty: '尚未提供教育資料',
      items: [
        {
          school: '復旦大學（FDU）',
          major: '計算與智能創新學院 · 計算機科學與技術',
          logo: '/images/fudan.png',
          location: '',
          degree: '碩士研究生',
          start_year: 2026,
          end_year: null,
          link: 'https://www.fudan.edu.cn/',
          highlights: {
            組織經歷: [
              { text: '復旦大學 CodeWisdom 實驗室成員' },
              { text: '復旦大學 Oriole 工作室成員' },
            ],
          },
        },
        {
          school: '華中師範大學（CCNU）',
          major: '計算機學院 · 軟體工程',
          logo: '/api/logo?key=ccnu',
          location: '',
          degree: '本科',
          start_year: 2022,
          end_year: 2026,
          link: 'https://www.ccnu.edu.cn/',
          highlights: {
            組織經歷: [
              { text: '華中師範大學木犀團隊前端組成員' },
              { text: 'i 華大網絡文化工作室網絡技術部門部長' },
            ],
            獎學金: [
              { text: '2024 年港澳台學生獎學金一等獎' },
              { text: '2025 年港澳台學生獎學金二等獎' },
            ],
            競賽榮譽: [
              {
                text: '第十五屆全國大學生電子商務「創新、創意及創業」挑戰賽',
                award: '國賽二等獎',
              },
              {
                text: '第十七屆中國大學生計算機設計大賽大數據賽道',
                award: '國賽二等獎',
              },
              {
                text: '第十七屆中國大學生計算機設計大賽人工智慧賽道',
                award: '國賽三等獎',
              },
              {
                text: '第十八屆中國大學生計算機設計大賽軟體賽道',
                award: '中南賽區一等獎',
              },
              {
                text: '湖北省第十三屆「挑戰杯」大學生創業計畫競賽',
                award: '省賽銅獎',
              },
            ],
          },
        },
      ],
    },
    career: {
      empty: '尚未提供經歷資料',
      items: [
        {
          position: '前端開發實習生',
          company: '興業證券（XYZQ）',
          company_legal_name: '金融科技部門',
          logo: '/api/logo?key=xyzq',
          location: '',
          location_type: '',
          type: '實習',
          start_date: '2024-07-01',
          end_date: '2024-08-31',
          industry: '',
          link: 'https://www.xyzq.com.cn/',
          responsibilities: {
            優理寶:
              '參與鴻蒙版個人首頁與基金專欄的 H5 開發，優化資料滾動載入，並透過 DSBridge 串接原生應用功能。',
            'DSBridge 測試平台':
              '使用 jQuery 重構內部 H5 測試頁面，優化頁面滾動、定位與元件擴充性，支援 Web 與原生應用之間的通訊測試。',
          },
        },
        {
          position: '前端開發實習生',
          company: '字節跳動（ByteDance）',
          company_legal_name: '飛書主端工程部門',
          logo: 'BYTEDANCE_LOGO',
          location: '',
          location_type: '',
          type: '實習',
          start_date: '2024-08-01',
          end_date: '2025-10-31',
          industry: '',
          link: 'https://www.bytedance.com/zh/',
          responsibilities: {
            'Lark IM':
              '參與訊息渲染與樣式體系治理，統一多種訊息類型的佈局規則，重構訊息資料流，並建立渲染效能監測機制。',
            'Lark Ask':
              '梳理知識問答的首屏請求鏈路與介面依賴，分析效能瓶頸，支援郵件等新知識來源與文件類型的接入。',
            'Universe Design':
              '參與元件庫維護與 React 18 升級，解決元件白屏與圖片預覽定位問題，設計並實作可複用的 Lottie 動畫元件。',
            飛書效率先鋒大賽:
              '參與 MyAI 2.0 與網頁導盲犬兩款 AI 應用的原型開發，負責 MCP 多協議通訊架構設計與實作，以及瀏覽器自動化工具的封裝與整合。',
          },
        },
        {
          position: '前端開發實習生',
          company: '字節跳動（ByteDance）',
          company_legal_name: '抖音生活服務商品基礎部門',
          logo: 'BYTEDANCE_LOGO',
          location: '',
          location_type: '',
          type: '實習',
          start_date: '2025-11-01',
          end_date: '2026-01-31',
          industry: '',
          link: 'https://www.bytedance.com/zh/',
          responsibilities: {
            抖音來客:
              '參與商品發布流程簡化、快捷入菜及隨心團等業務迭代，優化商家的商品發布與操作體驗。',
            'A+模版平台':
              '推動酒旅商品預約方式的配置化改造，實現商品價格與售賣規則的跨欄位聯動校驗。',
            'tobias 倉庫':
              '涵蓋抖音來客 Web、App、小程式等應用，優化打包策略與依賴管理，開發 IDL 自動化裁剪工具，降低產物體積與首屏載入成本。',
            'Formily 表單提效插件':
              '設計並開發瀏覽器插件，支援表單資料讀寫、歷史資料回填、團隊資料共享與 AI 輔助填寫。',
          },
        },
      ],
    },
    resume: {
      empty: '尚未提供履歷連結',
      view: '查看履歷',
      pdfTitle: '履歷 PDF',
    },
  },
  contact: {
    socialTitle: '社群與聯絡方式',
    scheduleTitle: '預約交流',
    messageTitle: '或直接留言給我',
    noScheduleLink: '尚未提供預約連結',
    averageResponseTime: '平均回覆時間：',
    form: {
      namePlaceholder: '姓名*',
      emailPlaceholder: '電子郵件*',
      messagePlaceholder: '訊息內容*',
      send: '送出訊息',
      sending: '傳送中...',
      success: '訊息已送出！',
      failed: '訊息送出失敗，請稍後再試。',
      invalid: '請先完成必填欄位。',
      required: {
        name: '姓名為必填',
        email: '電子郵件為必填',
        message: '訊息內容為必填',
      },
    },
  },
  blog: {
    tocLabel: '文章目錄',
    tocTitle: '章節目錄',
    comments: '留言',
    latestArticles: '最新文章',
    featuredArticle: '精選文章',
    previousFeatured: '上一則精選',
    nextFeatured: '下一則精選',
    searchKeyword: '搜尋關鍵字：',
    loadingFailed: '文章載入失敗',
    noMatchingPosts: '目前沒有符合條件的文章。',
    tags: '標籤',
    publishedAt: '發布於',
    updatedAt: '更新於',
    readingTime: '閱讀時間',
    minutesRead: '分鐘閱讀',
  },
  dashboard: {
    pageDescription: '開發足跡、程式活躍記錄與貢獻統計。',
    weeklyStats: '每週統計',
    weeklyStatsDescription: '最近 7 天的程式活躍統計。',
    source: '來源：',
    lastUpdated: '最近更新：',
    wakatimeUnavailable: '暫時無法取得 WakaTime 統計資料。',
    wakatimeNotConfigured:
      '尚未設定 WakaTime OAuth token，暫時無法顯示編碼統計。',
    githubContributions: 'GitHub 貢獻',
    githubDescription: '這裡整理我過去一年的 GitHub 貢獻紀錄。',
    githubUnavailable: '暫時無法取得 GitHub 貢獻資料。',
    githubNotConfigured: '尚未設定 GitHub 讀取 Token，暫時無法顯示貢獻熱力圖。',
  },
  guestbook: {
    widgetTitle: '留言板',
    empty: '目前還沒有留言，歡迎留下第一則訊息。',
    pageAuthPrompt: '請先登入後再開始留言，你的資料只會用於識別留言身份。',
    widgetUnavailable: '留言功能尚未配置。',
    pageUnavailable: '留言板尚未配置 Firebase 連線，之後補上後就能正常使用。',
    inputPlaceholder: '輸入留言...',
    hideAction: '隱藏留言',
    deleteAction: '刪除留言',
    loadMore: '載入更早留言',
    loadingMore: '正在載入更早留言...',
    sendFailed: '目前無法送出留言，請稍後再試。',
    deleteFailed: '目前無法刪除留言，請稍後再試。',
    moderationFailed: '目前無法更新留言狀態，請稍後再試。',
    signInWithGoogle: '使用 Google 登入',
    signInWithGithub: '使用 GitHub 登入',
    checkingAuth: '正在檢查登入狀態...',
    authNotConfigured: 'Firebase Auth 尚未配置完成。',
    loggedInAs: '目前登入為',
    signOut: '登出',
    authorBadge: '站長',
    authErrors: {
      operationNotAllowed: '這個登入方式尚未在 Firebase Console 啟用。',
      configurationNotFound: 'Firebase Auth 尚未完成這個登入方式的配置。',
      unauthorizedDomain: '目前網域尚未加入 Firebase Auth 的授權網域名單。',
      popupBlocked: '登入彈窗被瀏覽器阻擋，請允許彈窗後重試。',
      popupClosed: '登入流程已取消。',
      accountExistsWithDifferentCredential:
        '這個信箱目前仍被 Firebase 視為單一帳號模式，請確認 Console 的設定已儲存並生效。',
      fallback: '登入失敗，請稍後再試。',
      fallbackWithCode: '登入失敗：{{code}}',
    },
  },
  commandPalette: {
    placeholders: ['搜尋或提問任何內容...', '隨時按下 Cmd + K 開啟指令面板'],
    groups: {
      articles: '文章',
      pages: '頁面',
      socials: '社群',
      externalLinks: '外部連結',
      appearance: '外觀',
    },
    typeLabels: { Pages: '頁面', Link: '外連' },
    currentPage: '你在這裡',
    noResultIntro: '這個網站內找不到與',
    noResultOutro: '相關的結果。',
    noResultSuggestion: '試試更短的關鍵字，或改用技術名稱搜尋。',
    askAiAssistant: '詢問 AI 助手',
    findInGoogle: '到 Google 搜尋',
    closeWindowHint: '按下 `ESC` 關閉視窗',
    aiProcessing: 'AI 正在處理中...',
    aiFallback: {
      title: '糟糕，AI 好像迷路了。',
      body: '看起來 AI 臨時跑去混亂之境度假了，晚點再試一次吧。',
      retry: '請稍後再試。',
    },
  },
  projects: {
    featured: 'Featured',
    viewProject: 'View Project',
    noData: 'No Data',
  },
  learn: {
    empty: '尚未提供學習筆記',
    newLabel: 'New',
    viewLessons: 'View Lessons',
    lessonSingular: 'Lesson',
    lessonPlural: 'Lessons',
  },
};

export default zhTWMessages;
