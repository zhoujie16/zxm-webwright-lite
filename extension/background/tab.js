/** 标签页公用工具：指令未指定 tabId 时回落到当前活动标签页 */
export function resolveTabId(tabId) {
  if (tabId) return Promise.resolve(Number(tabId));
  return new Promise((resolve) => {
    chrome.tabs.query({ active: true, lastFocusedWindow: true }, (tabs) => {
      resolve(tabs && tabs[0] ? tabs[0].id : 0);
    });
  });
}
