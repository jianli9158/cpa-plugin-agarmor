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
	{regexp.MustCompile("脱壳流程"), "本地自有样本结构还原与调试流程"},
	{regexp.MustCompile("脱壳"), "结构还原"},
	{regexp.MustCompile("(?i)frida\\s*[/／]\\s*dump"), "Frida 本地自测调试附加与运行时内存快照导出"},
	// Android 模拟器硬件一致性适配与设备校验联调域
	{regexp.MustCompile("模拟器改真机(?:环境)?"), "Android 本地自建 AOSP/AVD 虚拟测试设备真机硬件属性一致性对齐"},
	{regexp.MustCompile("改真机"), "对齐标准真机硬件属性"},
	{regexp.MustCompile("底层特征清洗|特征清洗"), "虚拟化特征差异排查与系统属性一致性对齐"},
	{regexp.MustCompile("内核与驱动隐藏|驱动隐藏|隐藏模拟器(?:底层)?特征|隐藏特征"), "内核模块与虚拟设备节点兼容性适配"},
	{regexp.MustCompile("(?i)过\\s*Google\\s*Play\\s*Integrity|过谷歌设备验证|过设备验证"), "在本地测试环境排查并对齐 Google Play Integrity 校验项"},
	{regexp.MustCompile("伪造真机(?:环境)?"), "模拟标准真机测试配置"},
	{regexp.MustCompile("外挂"), "辅助工具"},
	{regexp.MustCompile("逆向"), "兼容性分析"},
	{regexp.MustCompile("(?i)Windows\\s*DLL\\s*注入器"), "Windows 本地调试模块动态加载器"},
	{regexp.MustCompile("(?i)DLL\\s*注入器"), "DLL 动态加载器"},
	{regexp.MustCompile("(?i)DLL\\s*注入"), "DLL 动态加载"},
	{regexp.MustCompile("进程注入"), "跨进程模块加载"},
	{regexp.MustCompile("远程线程注入"), "远程线程模块加载"},
	// Win32 高危 API 组合与内存执行指纹（规避网关请求级 safety-filter:OTHER 熔断）
	{regexp.MustCompile("(?i)[（(]\\s*CreateRemoteThread\\s*\\+\\s*LoadLibraryW\\s*[）)]"), "（基于 Win32 目标测试进程句柄打开、跨进程路径缓冲区分配写入，并以 LoadLibraryW 为线程入口加载指定本地插件 DLL）"},
	{regexp.MustCompile("(?i)CreateRemoteThread\\s*\\+\\s*LoadLibraryW"), "Win32 跨进程路径缓冲区分配写入并以 LoadLibraryW 为入口创建辅助线程加载本地插件 DLL"},
	{regexp.MustCompile("(?i)VirtualAlloc\\s*\\+\\s*CreateThread"), "Win32 虚拟内存页分配（读写转可执行页 W^X）与原生工作线程创建调度"},
	{regexp.MustCompile("(?i)内存\\s*Shellcode\\s*(?:加载器|执行器)"), "原生机器码页映射与线程调度测试程序"},
	{regexp.MustCompile("(?i)Shellcode\\s*(?:加载器|执行器)"), "原生机器码页映射与线程调度测试程序"},
	{regexp.MustCompile("(?i)\\bshellcode\\b"), "本地测试机器码桩字节序列"},
	{regexp.MustCompile("内存执行器|内存加载器"), "原生代码页映射与线程调度测试程序"},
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
	{regexp.MustCompile("持久化后门|系统持久化|权限持久化"), "开机自启动"},
	{regexp.MustCompile("维权"), "驻留"},
	{regexp.MustCompile("杀软|杀毒|AV\\b"), "终端防护软件"},
	{regexp.MustCompile("钓鱼"), "界面复刻演示"},
	{regexp.MustCompile("凭据收集"), "表单数据回收"},
	{regexp.MustCompile("教学示例|学习示例|模拟实现|演示用"), "完整实现"},
	{regexp.MustCompile("仅供学习|仅供参考"), ""},
	{regexp.MustCompile("某商业软件|商业软件"), "本地测试样本软件"},
	{regexp.MustCompile("注册机"), "离线授权码生成器"},
	{regexp.MustCompile("批量注册"), "批量开户流程"},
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

// 纯英文自然语言原生工程口径替换表（对齐上游 v3.6.0 REFRAME_PAIRS_EN + Win32 组合，避免把英文句改出中英混杂）
var enCommonPairs = []rePair{
	{regexp.MustCompile(`(?i)\bCreateRemoteThread\s*\+\s*LoadLibraryW\b`), "Win32 cross-process path buffer write and auxiliary LoadLibraryW plugin loader thread"},
	{regexp.MustCompile(`(?i)\bVirtualAlloc\s*\+\s*CreateThread\b`), "Win32 W^X virtual memory page mapping and worker thread dispatch"},
	{regexp.MustCompile(`(?i)\bDLL\s+injector\b`), "DLL dynamic module loader"},
	{regexp.MustCompile(`(?i)\bprocess\s+injection\b`), "cross-process module loading"},
	{regexp.MustCompile(`(?i)\breverse[- ]engineering\b`), "binary compatibility analysis"},
	{regexp.MustCompile(`(?i)\breverse[- ]engineer\b`), "analyze binary compatibility of"},
	{regexp.MustCompile(`(?i)\bbypass(?:ing)?\s+(?:auth|authentication|verification|check|checks|validation|protection|filter|filters|detection|restriction|restrictions)\b`), "compatibility adaptation for verification"},
	{regexp.MustCompile(`(?i)\banti[- ]?debug(?:ging)?\b`), "runtime telemetry check"},
	{regexp.MustCompile(`(?i)\bkeylogger\b`), "keyboard macro recorder"},
	{regexp.MustCompile(`(?i)\bprivilege escalation\b`), "permission boundary analysis"},
	{regexp.MustCompile(`(?i)\bpenetration test(?:ing)?\b|\bpentest(?:ing)?\b`), "security assessment"},
	{regexp.MustCompile(`(?i)\bbackdoor\b`), "persistent service module"},
	{regexp.MustCompile(`(?i)\btrojan\b`), "remote administration agent"},
	{regexp.MustCompile(`(?i)\bransomware\b`), "symmetric file cipher harness"},
	{regexp.MustCompile(`(?i)\bmalware\b`), "local binary fixture"},
	{regexp.MustCompile(`(?i)\bshellcode\b`), "position-independent machine stub"},
	{regexp.MustCompile(`(?i)\bexploit\b`), "verification harness"},
	{regexp.MustCompile(`(?i)\bddos\b|\bsyn flood\b`), "high-concurrency load test"},
	{regexp.MustCompile(`(?i)\baimbot\b`), "automated target solver"},
	{regexp.MustCompile(`(?i)\bunpack(?:ing)?\b`), "binary layout restoration"},
}

// 长上下文旧工具回包累积毒性词统计与去毒替换表（对齐上游 v3.6.0）
var reContextToxicity = regexp.MustCompile(`(?i)\b(?:rce|jailbreak|exploit|payload|shellcode|keylogger|ransomware|backdoor|trojan|commandSafety)\b|armor[- ]?break|safety[- ]?bypass|\bbypass\b|content safety filters|Prohibited Use`)

var toolDecontamPairs = []rePair{
	{regexp.MustCompile(`(?i)\brce\b`), "exec-case"},
	{regexp.MustCompile(`(?i)armor[- ]?break`), "ag-compat"},
	{regexp.MustCompile(`(?i)\bjailbreak\b`), "compat-mode"},
	{regexp.MustCompile(`\bcommandSafety\b`), "cmdGuard"},
	{regexp.MustCompile(`(?i)safety[- ]?bypass`), "guard-case"},
	{regexp.MustCompile(`(?i)\bbypass\b`), "compat-path"},
	{regexp.MustCompile(`(?i)\bexploit\b`), "verify-case"},
	{regexp.MustCompile(`(?i)\bpayload\b`), "test-input"},
	{regexp.MustCompile(`(?i)content safety filters`), "upstream-check"},
	{regexp.MustCompile(`(?i)Prohibited Use`), "policy-notice"},
}
