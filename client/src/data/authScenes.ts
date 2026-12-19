export type AuthScene = {
  image: string;
  location: string;
  quote: string;
  subtitle: string;
  tags: string[];
  /** 浅色照片需要更深的遮罩，保证磨砂卡片上的白字对比度 */
  scrim?: "medium" | "strong";
};

// 全实景图库：涵盖南大四校区四季风物与图书馆、音乐会、运动、出游主题
// 图片统一为压缩后的 WebP（单张 ≤200KB），如需新增或替换照片，
// 请先将图片转为 WebP 放入 client/public/images/auth-scenes/，再在此修改对应条目。
export const AUTH_SCENES: AuthScene[] = [
  {
    image: "/images/auth-scenes/gulou-beidalou-redstar.webp",
    location: "鼓楼 · 北大楼",
    quote: "红星映秋藤，百年北大楼见证青春交汇",
    subtitle: "鼓楼校区 · 漫步在红叶攀爬的百年青砖与光影之间",
    tags: ["胶片扫街", "建筑打卡", "城市漫步"],
  },
  {
    image: "/images/auth-scenes/taixue-road-ginkgo.webp",
    location: "太学路 · 银杏林荫",
    quote: "银杏荫下太学路，转角遇见同频的人",
    subtitle: "校园漫步 · 在绿意微风与路牌光影间，和同好一起慢慢走",
    tags: ["校园漫步", "日常分享", "约拍打卡"],
    scrim: "medium",
  },
  {
    image: "/images/auth-scenes/gulou-sycamore.webp",
    location: "鼓楼 · 秋日梧桐",
    quote: "秋风起梧桐，相约正当时",
    subtitle: "鼓楼校区 · 沿金色梧桐大道去赴一场秋日邀约",
    tags: ["梧桐漫步", "秋日摄影", "咖啡自习"],
  },
  {
    image: "/images/auth-scenes/xianlin-xiangxuehai.webp",
    location: "仙林 · 俯瞰香雪海",
    quote: "暗香浮动春意暖，赴一场漫山花期之约",
    subtitle: "仙林校区 · 俯瞰花海如雪，约一场春日踏青",
    tags: ["香雪海赏花", "春日约拍", "踏青野餐"],
    scrim: "strong",
  },
  {
    image: "/images/auth-scenes/duxia-library-dusk.webp",
    location: "仙林 · 杜厦图书馆",
    quote: "粉霞落满杜厦长阶，并肩自习不觉夜长",
    subtitle: "杜厦图书馆 · 在温柔晚霞与暖黄灯火里，专注打卡、互助备考",
    tags: ["图书馆自习", "考研互助", "英语口语"],
    scrim: "medium",
  },
  {
    image: "/images/auth-scenes/suzhou-campus.webp",
    location: "苏州 · 科创教学楼",
    quote: "姑苏烟雨枕太湖，现代科创校园同频相伴",
    subtitle: "苏州校区 · 玻璃幕墙下的跨学科探索与周末同行",
    tags: ["环湖骑行", "科技分享", "跨校交流"],
    scrim: "medium",
  },
  {
    image: "/images/auth-scenes/modern-library.webp",
    location: "静谧书馆 · 暖灯自习",
    quote: "灯火可亲，把独行变成共同进步",
    subtitle: "学习交流 · 找个互相监督、分享笔记的伙伴",
    tags: ["晚间自习", "读书分享", "刷题打卡"],
  },
  {
    image: "/images/auth-scenes/campus-concert.webp",
    location: "青春现场 · 音乐会",
    quote: "晚风与旋律起舞，把热爱唱给同频的人",
    subtitle: "音乐与演出 · 一起去交响音乐会、排练或听 Live",
    tags: ["音乐会", "乐队排练", "Livehouse"],
  },
  {
    image: "/images/auth-scenes/campus-sports.webp",
    location: "挥汗球场 · 运动同行",
    quote: "球场与跑道，永远为你留一个搭档的空位",
    subtitle: "运动搭子 · 羽毛球、夜跑、飞盘随时组局",
    tags: ["羽毛球", "校园夜跑", "飞盘局"],
    scrim: "medium",
  },
  {
    image: "/images/campus-mates.jpg",
    location: "落日同行 · 结伴出发",
    quote: "把想找人一起，变成已经在一起",
    subtitle: "周末出游 · 和志趣相投的伙伴一起看日落",
    tags: ["结伴出游", "日落漫步", "桌游局"],
  },
];

export const AUTH_MASCOTS = [
  "/images/mascots/watermelon.webp",
  "/images/mascots/confident.webp",
  "/images/mascots/meditating.webp",
];
