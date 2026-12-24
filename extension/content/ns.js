/**
 * 命名空间初始化：页面代理与工作台两个内容脚本入口共用
 * 保证任意一个入口先执行时 NS.adapters / NS.agent 都存在
 */
(function () {
  const NS = (window.ZXM_WB = window.ZXM_WB || {});
  NS.adapters = NS.adapters || {};
  NS.agent = NS.agent || {};
})();
