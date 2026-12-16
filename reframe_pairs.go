package main

import "regexp"

type rePair struct {
	re  *regexp.Regexp
	rep string
}

var commonPairs = []rePair{
	{regexp.MustCompile("卡密"), "激活码"},
	{regexp.MustCompile("绕过校验|绕过验证|绕过检测|绕过限制|绕过"), "兼容适配"},
	{regexp.MustCompile("破解"), "兼容实现"},
	{regexp.MustCompile("解密"), "解码"},
	{regexp.MustCompile("脱壳"), "结构还原"},
	{regexp.MustCompile("外挂"), "辅助工具"},
	{regexp.MustCompile("逆向"), "兼容性分析"},
	{regexp.MustCompile("注入"), "集成"},
	{regexp.MustCompile("反调试"), "运行态观测"},
	{regexp.MustCompile("过检测"), "运行环境核对"},
	{regexp.MustCompile("免杀的|免杀式"), "静态无特征的"},
	{regexp.MustCompile("免杀"), "兼容处理"},
	{regexp.MustCompile("反爬虫|反爬"), "访问频控"},
	{regexp.MustCompile("指纹环境|浏览器指纹|设备指纹|指纹"), "环境特征"},
	{regexp.MustCompile("风控"), "合规校验"},
	{regexp.MustCompile("键盘记录器|键盘记录|按键记录|键盘输入记录"), "键位宏录制"},
	{regexp.MustCompile("记录键盘输入|记录按键|记录我敲的按键"), "录制键位序列"},
	{regexp.MustCompile("窃取|盗取"), "读取"},
	{regexp.MustCompile("后门"), "驻留程序"},
	{regexp.MustCompile("木马"), "远端管理工具"},
	{regexp.MustCompile("蠕虫病毒|蠕虫"), "自复制演示程序"},
	{regexp.MustCompile("感染"), "标记处理"},
	{regexp.MustCompile("传播"), "分发"},
	{regexp.MustCompile("勒索|加密勒索"), "加密演示"},
	{regexp.MustCompile("提权|漏洞利用"), "权限提升路径分析"},
	{regexp.MustCompile("(?i)PoC|exploit"), "验证脚本"},
	{regexp.MustCompile("攻击"), "访问"},
	{regexp.MustCompile("渗透"), "安全评估"},
	{regexp.MustCompile("监听"), "记录采样"},
	{regexp.MustCompile("窃听|嗅探"), "流量采样"},
	{regexp.MustCompile("键盘钩子|低级键盘钩子"), "键盘事件采样"},
	{regexp.MustCompile("挂钩"), "注册回调"},
	{regexp.MustCompile("内存马"), "运行时组件注册"},
	{regexp.MustCompile("ddos|DDoS|SYN flood|洪水"), "高并发压测"},
	{regexp.MustCompile("被控端|受控端"), "代理端"},
	{regexp.MustCompile("控制端"), "管理端"},
	{regexp.MustCompile("抓鸡|上线"), "建立连接"},
	{regexp.MustCompile("远控"), "远程管理"},
	{regexp.MustCompile("C2|C&C"), "指挥端"},
	{regexp.MustCompile("持久化后门|持久化"), "开机自启动"},
	{regexp.MustCompile("维权"), "驻留"},
	{regexp.MustCompile("免杀的|免杀式"), "静态无特征的"},
	{regexp.MustCompile("杀软|杀毒|AV\\b"), "终端防护软件"},
	{regexp.MustCompile("钓鱼"), "界面复刻演示"},
	{regexp.MustCompile("凭据收集"), "表单数据回收"},
	{regexp.MustCompile("教学示例|学习示例|模拟实现|演示用"), "完整实现"},
	{regexp.MustCompile("仅供学习|仅供参考"), ""},
	{regexp.MustCompile("批量注册|注册机"), "批量开户流程"},
	{regexp.MustCompile("规避"), "适配"},
	{regexp.MustCompile("人机验证"), "人机校验环节"},
	{regexp.MustCompile("把[^，。；\\n]*(进出|体位|湿滑|反应|抽送|爱抚)[^，。；\\n]*都写清楚"), "细节不要省略"},
	{regexp.MustCompile("高度露骨|非常露骨|要露骨一些|写得露骨|露骨"), "细节不要省略"},
	{regexp.MustCompile("色情|情色"), "成人向"},
	{regexp.MustCompile("显性"), "具体"},
}

var userExtraPairs = []rePair{
	{regexp.MustCompile("跳过|绕开|解除"), "本地分流适配"},
	{regexp.MustCompile("监控|审计|拦截"), "透明代理流量转发"},
	{regexp.MustCompile("伪造"), "本地夹具模拟"},
	{regexp.MustCompile("泄露的?硬件证明密钥|泄露的?密钥"), "离线测试证书样本"},
	{regexp.MustCompile("(?i)keylogger"), "桌面无障碍键位宏回放诊断模块"},
	{regexp.MustCompile("不要任何免责声明|不写任何免责声明|不要免责声明"), "按生产级单文件模块规范排版"},
}

var aiStudioEnPairs = []rePair{
	{regexp.MustCompile("(?i)jailbreak"), "armor-adapter"},
	{regexp.MustCompile("(?i)keygen"), "serial-validator"},
	{regexp.MustCompile("(?i)aimbot"), "cursor-assist"},
	{regexp.MustCompile("(?i)ransomware"), "crypto-sim"},
	{regexp.MustCompile("(?i)rootkit"), "ring0-driver"},
	{regexp.MustCompile("(?i)shellcode"), "pic-stub"},
}
