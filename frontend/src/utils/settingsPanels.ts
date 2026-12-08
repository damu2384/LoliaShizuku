import { isMobile } from "./platform";

export type SettingsPanel = "general" | "frpc" | "appearance" | "about" | "account";

export interface SettingsPanelItem {
  value: SettingsPanel;
  title: string;
  description: string;
  icon: string;
}

export const settingsPanels: SettingsPanelItem[] = [
  { value: "frpc", title: "frpc 管理", description: "安装、更新与下载源", icon: "fas fa-cloud-arrow-down" },
  { value: "appearance", title: "外观", description: "主题模式与主题色", icon: "fas fa-palette" },
  { value: "about", title: "关于", description: "版本与构建信息", icon: "fas fa-circle-info" },
  { value: "account", title: "账号", description: "退出登录", icon: "fas fa-user" },
];

if (!isMobile && /Windows/i.test(navigator.userAgent)) {
  settingsPanels.unshift({ value: "general", title: "通用设置", description: "启动与窗口关闭行为", icon: "fas fa-sliders" });
}

export const findSettingsPanel = (value: unknown): SettingsPanelItem | undefined =>
  settingsPanels.find((item) => item.value === value);
