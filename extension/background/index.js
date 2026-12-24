/**
 * Service Worker 入口：注册消息转发、注入调试面板、同步网络记录开关、启动指令通道与保活
 */
import { registerMessageHandlers } from './api.js';
import { connectAgent, startKeepAlive, watchServerPort } from './agent.js';
import { watchPageLoad } from './debug.js';
import { syncNetHook, watchNetSwitch } from './net.js';

// 监听必须在顶层同步注册，否则 Service Worker 唤醒后可能错过消息
registerMessageHandlers();
watchPageLoad();
syncNetHook();
watchNetSwitch();
startKeepAlive();
watchServerPort();
connectAgent();
