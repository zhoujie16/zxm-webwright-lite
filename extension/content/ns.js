/**
 * 命名空间初始化：页面代理的内容脚本入口共用（manifest 的 js 数组里排在最前面）
 * 保证后面几个模块执行时 NS.agent 已经存在
 */
(function () {
  const NS = (window.ZXM_WB = window.ZXM_WB || {});
  NS.agent = NS.agent || {};
})();
