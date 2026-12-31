import type { Messages } from './message-types';

const enMessages: Messages = {
  site: {
    name: 'BlackishGreen B.G.',
    title: 'BlackishGreen B.G. Personal Site',
    description:
      'A personal website and notes hub by BlackishGreen B.G., with articles synced and published from a Feishu knowledge base.',
    profileGreeting: 'Hi, I am BlackishGreen B.G. 👋',
    profileBio:
      'I’m a master’s student at Fudan University’s CodeWisdom Lab, where I research AI agents and visual defect detection in user interfaces. I focus on modern web development and applied AI engineering, with expertise in complex systems architecture and engineering governance. At ByteDance, I helped develop enterprise software and improve its architecture. I now work on WisePen, an AI-native education platform, at Oriole Studio. My long-term goal is to combine software engineering and LLM-based agents to build intelligent software systems that remain reliable as they evolve.',
    profileFacts: ['🇹🇼 Taoyuan, Taiwan ＆ 🇨🇳 Yangpu, Shanghai'],
    homeSkillsTitle: 'Tools I Use',
    homeServicesTitle: 'What I Am Focused On',
    homeServicesDescription:
      'My current focus is balancing school and internships while continuing to learn AI Agent technologies and contributing to open-source communities.',
    homeServicesCardTitle: 'Let’s Work Together',
    homeServicesCardDescription:
      'I am open to collaborations and development work. Feel free to reach out by email and let’s see how we can work together.',
    aboutPageDescription:
      'Get to know me through my experiences and the path I have taken.',
    contactPageDescription:
      'Find me here for a chat, collaboration, or an exchange of ideas.',
    bookCallTitle: 'Book a Feishu Meeting',
    bookCallDescription:
      'If you want to collaborate, talk about engineering, or discuss a project, you can book time with me through Feishu Meetings.',
    bookCallDuration: 'UTC+8 Daily 14:00 - 21:00',
    bookCallTool: 'Feishu Meetings',
    contactResponseTime: 'within half a day',
    navGroupLabels: {
      apps: 'Apps',
      theme: 'Theme',
      language: 'Language',
    },
  },
  nav: {
    home: 'Home',
    dashboard: 'Dashboard',
    projects: 'Projects',
    blog: 'Blog',
    learn: 'Learn',
    about: 'About',
    contact: 'Contact',
    guestbook: 'Guestbook',
    playground: 'JS Playground',
    email: 'Email',
    github: 'GitHub',
  },
  pages: {
    aboutTitle: 'About',
    contactTitle: 'Contact',
    blogTitle: 'Blog',
    dashboardTitle: 'Dashboard',
    guestbookTitle: 'Guestbook',
    guestbookDescription: 'Leave a greeting or share what is on your mind.',
    learnTitle: 'Learning Notes',
    learnDescription:
      'Notes, research reflections, and topics I revisit along the way.',
    projectsTitle: 'Projects',
    projectsDescription:
      'Hands-on projects, experiments, and work I continue to grow.',
    playgroundTitle: 'JavaScript Playground',
    playgroundDescription:
      'A simple space to experiment with JS, write code, and see the results',
    notFoundDescription:
      'This page does not exist or has already been removed.',
  },
  common: {
    copyCode: 'Copy to Clipboard',
    codeCopied: 'Copied',
    loading: 'Loading',
    loadingEllipsis: 'Loading...',
    noData: 'No data',
    back: 'Back',
    searchArticles: 'Search articles',
    viewDetails: 'View details',
    hideDetails: 'Hide details',
    present: 'Present',
  },
  locale: {
    switcherAriaLabel: 'Switch language',
    options: {
      'zh-TW': { label: '🇹🇼 繁體中文', shortLabel: '繁中' },
      'zh-CN': { label: '🇨🇳 简体中文', shortLabel: '简中' },
      en: { label: '🇺🇸 English', shortLabel: 'EN' },
    },
  },
  theme: {
    toggleLabel: 'Toggle theme',
    light: 'Light mode',
    dark: 'Dark mode',
    switchToLight: 'Switch to light mode',
    switchToDark: 'Switch to dark mode',
  },
  home: {
    contactButton: 'Go to contact page',
    viewAllArticles: 'View all articles',
  },
  about: {
    tabs: {
      story: 'Story',
      resume: 'Resume',
      career: 'Experience',
      education: 'Education',
    },
    storyHtml: `
<p>Hello, and thanks for visiting my website.</p>
<p>I’m BlackishGreen B.G., a master’s student at Fudan University’s CodeWisdom Lab. My research and engineering work focus on software engineering methods and how we build complex systems. I study how AI agents manage context and long-term memory, and how to use vision models to detect and locate defects in user interfaces.</p>
<p>I focus on modern full-stack web development and applied AI engineering. My areas of expertise are software architecture for complex systems and engineering governance.</p>
<p>I started with React and Next.js, developed a foundation in frontend engineering, and gradually expanded my work across the web stack. I pay close attention to how data flows through a system and where to draw module boundaries. I design abstractions with long-term maintainability in mind. When a particular design in a framework or system catches my interest, I explore the reasoning behind it, the trade-offs involved, and how it works under the hood.</p>
<p>I explore how to integrate large language models and AI agents into real applications. Along the way, I’ve gained hands-on experience designing communication architectures that support multiple protocols, building interfaces that let agents use tools, and developing systems in which models guide task execution.</p>
<p>While studying software engineering at Central China Normal University, I developed my engineering skills through competitions, campus tech teams, and internships. At ByteDance, I worked with the Feishu and Douyin Life Services teams to develop complex business systems, improve their architecture, and make development more efficient. That work gave me experience designing and governing enterprise software systems.</p>
<p>I’m also part of the team at Fudan University’s Oriole Studio building WisePen, an AI-native platform for teaching, learning, and research in higher education.</p>
<p>I value clear, efficient communication and teamwork. I enjoy learning by solving complex engineering problems, and I’m always looking for ways to combine established engineering practices with emerging AI technologies.</p>
<p>I plan to continue working at the intersection of software engineering and intelligent systems, studying the methods and engineering practices behind complex software powered by large language models. I look forward to exchanging ideas and collaborating with talented people to build systems and products that people find genuinely useful.</p>
`,
    education: {
      empty: 'No education entries yet.',
      items: [
        {
          school: 'Fudan University (FDU)',
          major:
            'Computer Science and Technology, College of Computer Science and Artificial Intelligence',
          logo: '/images/fudan.png',
          location: '',
          degree: 'Master’s student',
          start_year: 2026,
          end_year: null,
          link: 'https://www.fudan.edu.cn/',
          highlights: {
            Organizations: [
              { text: 'Member of the CodeWisdom Lab at Fudan University' },
              { text: 'Member of Oriole Studio at Fudan University' },
            ],
          },
        },
        {
          school: 'Central China Normal University (CCNU)',
          major: 'Software Engineering, School of Computer Science',
          logo: '/api/logo?key=ccnu',
          location: '',
          degree: 'Undergraduate',
          start_year: 2022,
          end_year: 2026,
          link: 'https://www.ccnu.edu.cn/',
          highlights: {
            Organizations: [
              {
                text: 'Member of the Muxi frontend team at Central China Normal University',
              },
              {
                text: 'Head of the Network Technology Department at i Huada Network Culture Studio',
              },
            ],
            Scholarships: [
              {
                text: '2024 First-Class Scholarship for Students from Hong Kong, Macao and Taiwan',
              },
              {
                text: '2025 Second-Class Scholarship for Students from Hong Kong, Macao and Taiwan',
              },
            ],
            'Competition honors': [
              {
                text: '15th National College Student E-commerce Innovation, Creativity and Entrepreneurship Challenge',
                award: 'National Second Prize',
              },
              {
                text: '17th Chinese Collegiate Computing Competition, Big Data',
                award: 'National Second Prize',
              },
              {
                text: '17th Chinese Collegiate Computing Competition, Artificial Intelligence',
                award: 'National Third Prize',
              },
              {
                text: '18th Chinese Collegiate Computing Competition, Software',
                award: 'First Prize, Central and Southern China Region',
              },
              {
                text: '13th Hubei Challenge Cup College Student Entrepreneurship Plan Competition',
                award: 'Provincial Bronze Award',
              },
            ],
          },
        },
      ],
    },
    career: {
      empty: 'No experience entries yet.',
      items: [
        {
          position: 'Frontend Engineering Intern',
          company: 'Industrial Securities (XYZQ)',
          company_legal_name: 'FinTech Department',
          logo: '/api/logo?key=xyzq',
          location: '',
          location_type: '',
          type: 'Internship',
          start_date: '2024-07-01',
          end_date: '2024-08-31',
          industry: '',
          link: 'https://www.xyzq.com.cn/',
          responsibilities: {
            Youlibao:
              'Developed web pages for user profiles and the funds section of the HarmonyOS app. Improved how the pages load data during scrolling and used DSBridge to call native app features.',
            'DSBridge testing platform':
              'Rebuilt the internal web test pages with jQuery to test communication between web pages and native apps. Improved scrolling and positioning and made the components easier to extend.',
          },
        },
        {
          position: 'Frontend Engineering Intern',
          company: 'ByteDance',
          company_legal_name: 'Feishu Core Client Engineering',
          logo: 'BYTEDANCE_LOGO',
          location: '',
          location_type: '',
          type: 'Internship',
          start_date: '2024-08-01',
          end_date: '2025-10-31',
          industry: '',
          link: 'https://www.bytedance.com/zh/',
          responsibilities: {
            'Lark IM':
              'Standardized layouts across message types, reworked how message data flows through the UI, and added monitoring for rendering performance.',
            'Lark Ask':
              'Mapped API requests and dependencies for the initial load of the knowledge Q&A interface, analyzed performance bottlenecks, and added support for new document types and knowledge sources such as email.',
            'Universe Design':
              'Maintained the component library and helped upgrade it to React 18. Fixed blank screens and image preview positioning issues and built a reusable Lottie animation component.',
            'Feishu Efficiency Pioneer Competition':
              'Helped build two AI prototypes, MyAI 2.0 and Web Guide Dog. Designed and implemented an MCP communication layer supporting multiple protocols and integrated browser automation tools for the AI assistants.',
          },
        },
        {
          position: 'Frontend Engineering Intern',
          company: 'ByteDance',
          company_legal_name: 'Douyin Life Services, Product Foundations Team',
          logo: 'BYTEDANCE_LOGO',
          location: '',
          location_type: '',
          type: 'Internship',
          start_date: '2025-11-01',
          end_date: '2026-01-31',
          industry: '',
          link: 'https://www.bytedance.com/zh/',
          responsibilities: {
            'Douyin Laike':
              'Simplified how merchants publish products, helped roll out quick menu entry, and improved navigation for the Suixintuan group buying feature.',
            'A+ Template Platform':
              'Made booking options for hotels and travel products configurable and added cross-field validation for prices and sales rules.',
            'tobias repository':
              'Optimized bundling and dependency management for Douyin Laike’s web, app, and mini program code. Built a tool to automatically remove unused IDL code, reducing bundle sizes and the amount of code loaded on startup.',
            'Formily browser extension':
              'Designed and built a browser extension that reads and writes form fields, restores past entries, lets teams share form data, and uses AI to help fill in forms.',
          },
        },
      ],
    },
    resume: {
      empty: 'No resume link is available yet.',
      view: 'View resume',
      pdfTitle: 'Resume PDF',
    },
  },
  contact: {
    socialTitle: 'Socials and Contact',
    scheduleTitle: 'Schedule a Chat',
    messageTitle: 'Or send me a direct message',
    noScheduleLink: 'No booking link is available yet.',
    averageResponseTime: 'Average response time:',
    form: {
      namePlaceholder: 'Name*',
      emailPlaceholder: 'Email*',
      messagePlaceholder: 'Message*',
      send: 'Send message',
      sending: 'Sending...',
      success: 'Message sent!',
      failed: 'Failed to send the message. Please try again later.',
      invalid: 'Please complete the required fields first.',
      required: {
        name: 'Name is required',
        email: 'Email is required',
        message: 'Message is required',
      },
    },
  },
  blog: {
    tocLabel: 'Article contents',
    tocTitle: 'Contents',
    comments: 'Comments',
    latestArticles: 'Latest articles',
    featuredArticle: 'Featured article',
    previousFeatured: 'Previous featured article',
    nextFeatured: 'Next featured article',
    searchKeyword: 'Search keyword:',
    loadingFailed: 'Failed to load articles',
    noMatchingPosts: 'No articles match the current filters.',
    tags: 'Tags',
    publishedAt: 'Published on',
    updatedAt: 'Updated on',
    readingTime: 'Reading time',
    minutesRead: 'min read',
  },
  dashboard: {
    pageDescription:
      'Development milestones, coding activity, and contribution stats.',
    weeklyStats: 'Weekly stats',
    weeklyStatsDescription: 'Coding activity over the last 7 days.',
    source: 'Source:',
    lastUpdated: 'Last updated:',
    wakatimeUnavailable: 'WakaTime stats are temporarily unavailable.',
    wakatimeNotConfigured:
      'A WakaTime OAuth token is not configured yet, so coding stats cannot be shown.',
    githubContributions: 'GitHub contributions',
    githubDescription:
      'A summary of my GitHub contribution activity over the past year.',
    githubUnavailable: 'GitHub contribution data is temporarily unavailable.',
    githubNotConfigured:
      'A GitHub read token is not configured yet, so the contribution heatmap cannot be shown.',
  },
  guestbook: {
    widgetTitle: 'Guestbook',
    empty: 'No messages yet. Be the first one to leave a note.',
    pageAuthPrompt:
      'Please sign in before leaving a message. Your profile is only used to identify your posts.',
    widgetUnavailable: 'The guestbook widget is not configured yet.',
    pageUnavailable:
      'Firebase is not configured for the guestbook yet, so the page is not available.',
    inputPlaceholder: 'Write a message...',
    hideAction: 'Hide message',
    deleteAction: 'Delete message',
    loadMore: 'Load older messages',
    loadingMore: 'Loading older messages...',
    sendFailed: 'Unable to send the message right now.',
    deleteFailed: 'Unable to delete the message right now.',
    moderationFailed: 'Unable to update the message status right now.',
    signInWithGoogle: 'Continue with Google',
    signInWithGithub: 'Continue with GitHub',
    checkingAuth: 'Checking sign-in status...',
    authNotConfigured: 'Firebase Auth is not configured yet.',
    loggedInAs: 'Signed in as',
    signOut: 'Sign out',
    authorBadge: 'Owner',
    authErrors: {
      operationNotAllowed:
        'This sign-in provider is not enabled in Firebase Console.',
      configurationNotFound:
        'Firebase Auth is not fully configured for this provider yet.',
      unauthorizedDomain:
        'The current domain is not listed as an authorized Firebase Auth domain.',
      popupBlocked:
        'The sign-in popup was blocked by your browser. Please allow popups and try again.',
      popupClosed: 'The sign-in flow was canceled.',
      accountExistsWithDifferentCredential:
        'This email is still treated as a single-provider account in Firebase. Please verify the Console settings are saved and active.',
      fallback: 'Sign-in failed. Please try again later.',
      fallbackWithCode: 'Sign-in failed: {{code}}',
    },
  },
  commandPalette: {
    placeholders: [
      'Search or ask anything...',
      'Press Cmd + K to open the command palette anytime',
    ],
    groups: {
      articles: 'Articles',
      pages: 'Pages',
      socials: 'Socials',
      externalLinks: 'External links',
      appearance: 'Appearance',
    },
    typeLabels: { Pages: 'Page', Link: 'Link' },
    currentPage: 'You are here',
    noResultIntro: 'No result found for',
    noResultOutro: 'on this website.',
    noResultSuggestion:
      'Try a shorter keyword or search for a technology name.',
    askAiAssistant: 'Ask AI assistant',
    findInGoogle: 'Search on Google',
    closeWindowHint: 'Press `ESC` to close this window',
    aiProcessing: 'AI is processing...',
    aiFallback: {
      title: 'Oops, the AI seems to be lost.',
      body: 'Looks like it wandered off into the land of confusion. Please try again a bit later.',
      retry: 'Please try again later.',
    },
  },
  projects: {
    featured: 'Featured',
    viewProject: 'View project',
    noData: 'No data',
  },
  learn: {
    empty: 'No learning notes are available yet.',
    newLabel: 'New',
    viewLessons: 'View lessons',
    lessonSingular: 'Lesson',
    lessonPlural: 'Lessons',
  },
};

export default enMessages;
