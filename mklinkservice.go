package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/text/encoding/simplifiedchinese"
)

// 链接类型，对应 Windows mklink 命令的四个开关。
const (
	// LinkTypeFile 文件符号链接：mklink <link> <target>
	LinkTypeFile = "file"
	// LinkTypeDirectory 目录符号链接：mklink /D <link> <target>
	LinkTypeDirectory = "directory"
	// LinkTypeJunction 目录联接：mklink /J <link> <target>
	LinkTypeJunction = "junction"
	// LinkTypeHard 硬链接：mklink /H <link> <target>
	LinkTypeHard = "hard"
)

// PathInfo 描述一个本地路径，供前端做输入检查与自动填充。
type PathInfo struct {
	Path      string
	Exists    bool
	IsDir     bool
	Name      string
	Parent    string
	Extension string
}

// LinkRequest 是一次创建链接所需的全部参数。
type LinkRequest struct {
	Target string
	Link   string
	Type   string
}

// LinkResult 是一次创建操作的结果。
type LinkResult struct {
	Success bool
	Message string
	Command string
	Output  string
	Target  string
	Link    string
	Type    string
	Conflict bool // 链接路径与已有文件重名，创建被停止
}

// HistoryEntry 是历史记录中的一条。
type HistoryEntry struct {
	ID        string
	CreatedAt string
	Target    string
	Link      string
	Type      string
	Success   bool
	Message   string
}

// MklinkService 封装 Windows mklink 命令及配套的便捷操作。
type MklinkService struct {
	mu      sync.Mutex
	history []HistoryEntry
	loaded  bool
	window  application.Window
}

// setWindow 保存主窗口引用，用于同步原生窗口背景色。
func (s *MklinkService) setWindow(window application.Window) {
	s.window = window
}

// PrivilegeStatus 是符号链接权限自检的结果。
type PrivilegeStatus struct {
	CanSymlink bool // 实测：当前进程能否真的创建符号链接
	IsAdmin    bool // 进程是否以管理员（高完整性级别）运行
	DevMode    bool // Windows 开发者模式是否开启
}

// SetWindowBackground 把原生窗口背景色设为指定的十六进制颜色。
func (s *MklinkService) SetWindowBackground(hex string) error {
	r, g, b, err := parseHexColor(hex)
	if err != nil {
		return err
	}
	if s.window != nil {
		s.window.SetBackgroundColour(application.NewRGB(r, g, b))
	}
	return nil
}

// ServiceName 用于在 Wails 日志中标识该服务。
func (s *MklinkService) ServiceName() string {
	return "MklinkService"
}

// ServiceStartup 在服务启动时初始化历史记录存储。
func (s *MklinkService) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	s.ensureHistoryLoaded()
	return nil
}

// InspectPath 规范化路径并返回它的基本信息。
func (s *MklinkService) InspectPath(path string) PathInfo {
	clean := normalizePath(path)
	info := PathInfo{Path: clean}
	if clean == "" {
		return info
	}
	info.Name = filepath.Base(clean)
	info.Parent = filepath.Dir(clean)
	info.Extension = filepath.Ext(info.Name)

	st, err := os.Lstat(clean)
	if err != nil {
		return info
	}
	info.Exists = true
	info.IsDir = st.IsDir()
	return info
}

// SuggestLinkName 根据源路径给出默认的链接名称。
func (s *MklinkService) SuggestLinkName(target string) string {
	clean := normalizePath(target)
	if clean == "" {
		return ""
	}
	return filepath.Base(clean)
}

// PickFiles 打开文件选择对话框，返回选中的文件路径。
func (s *MklinkService) PickFiles(initialDir string, allowMultiple bool) []string {
	app := application.Get()
	if app == nil {
		return nil
	}
	return selectPaths(app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:                   "选择要链接的文件",
		ButtonText:              "选择",
		CanChooseFiles:          true,
		CanChooseDirectories:    false,
		CanCreateDirectories:    false,
		AllowsMultipleSelection: allowMultiple,
		Directory:               dialogDirectory(initialDir),
	}), allowMultiple)
}

// PickFolders 打开文件夹选择对话框，返回选中的文件夹路径。
func (s *MklinkService) PickFolders(initialDir string, allowMultiple bool) []string {
	app := application.Get()
	if app == nil {
		return nil
	}
	return selectPaths(app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:                   "选择要链接的文件夹",
		ButtonText:              "选择",
		CanChooseFiles:          false,
		CanChooseDirectories:    true,
		CanCreateDirectories:    false,
		AllowsMultipleSelection: allowMultiple,
		Directory:               dialogDirectory(initialDir),
	}), allowMultiple)
}

// PickTargetDirectory 打开目录选择对话框，用于指定链接存放位置。
func (s *MklinkService) PickTargetDirectory(initialDir string) string {
	app := application.Get()
	if app == nil {
		return ""
	}
	paths := selectPaths(app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:                "选择链接存放的目录",
		ButtonText:           "选择目录",
		CanChooseFiles:       false,
		CanChooseDirectories: true,
		CanCreateDirectories: true,
		Directory:            dialogDirectory(initialDir),
	}), false)
	if len(paths) == 0 {
		return ""
	}
	return paths[0]
}

// CreateLink 调用 Windows 的 mklink 命令创建一条链接。
func (s *MklinkService) CreateLink(req LinkRequest) LinkResult {
	result := s.createOne(req)
	return result
}

// CreateBatch 批量创建多条链接，单条失败不影响其余条目。
func (s *MklinkService) CreateBatch(reqs []LinkRequest) []LinkResult {
	results := make([]LinkResult, 0, len(reqs))
	for _, req := range reqs {
		results = append(results, s.createOne(req))
	}
	return results
}

// GetHistory 返回最近的创建记录（最新在前）。
func (s *MklinkService) GetHistory() []HistoryEntry {
	s.ensureHistoryLoaded()
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]HistoryEntry, len(s.history))
	copy(result, s.history)
	return result
}

// RemoveHistory 删除一条历史记录。
func (s *MklinkService) RemoveHistory(id string) {
	s.ensureHistoryLoaded()
	s.mu.Lock()
	defer s.mu.Unlock()
	filtered := s.history[:0]
	for _, entry := range s.history {
		if entry.ID != id {
			filtered = append(filtered, entry)
		}
	}
	s.history = filtered
	s.saveHistoryLocked()
}

// ClearHistory 清空全部历史记录。
func (s *MklinkService) ClearHistory() {
	s.ensureHistoryLoaded()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.history = nil
	s.saveHistoryLocked()
}

// RevealPath 在资源管理器中定位文件或目录。
func (s *MklinkService) RevealPath(path string) error {
	clean := normalizePath(path)
	if clean == "" {
		return errors.New("路径为空")
	}
	if st, err := os.Lstat(clean); err == nil && !st.IsDir() {
		return newCommand("explorer", "/select,"+clean).Start()
	}
	if _, err := os.Stat(clean); err != nil {
		return fmt.Errorf("路径不存在：%s", clean)
	}
	return newCommand("explorer", clean).Start()
}

// OpenTarget 打开链接指向的目标（跟随符号链接）。
func (s *MklinkService) OpenTarget(path string) error {
	clean := normalizePath(path)
	if clean == "" {
		return errors.New("路径为空")
	}
	if _, err := os.Stat(clean); err != nil {
		return fmt.Errorf("目标不存在：%s", clean)
	}
	return newCommand("explorer", clean).Start()
}

// SuggestUniqueName 在目录内基于基准名生成第一个不冲突的文件名，
// 形如 base → base (2) → base (3)……保留原扩展名。
func (s *MklinkService) SuggestUniqueName(dir, base string) string {
	cleanDir := normalizePath(dir)
	base = strings.TrimSpace(base)
	if cleanDir == "" || base == "" {
		return base
	}
	stem := base
	ext := filepath.Ext(base)
	if ext != "" && !strings.EqualFold(ext, base) {
		stem = strings.TrimSuffix(base, ext)
	}
	candidate := func(i int) string {
		if i == 1 {
			return stem + ext
		}
		return fmt.Sprintf("%s (%d)%s", stem, i, ext)
	}
	for i := 1; i <= 100; i++ {
		name := candidate(i)
		if _, err := os.Lstat(filepath.Join(cleanDir, name)); err != nil {
			return name
		}
	}
	return candidate(101)
}

// CheckPrivilege 自检当前环境能否创建符号链接：
// 直接在临时目录里试建一个符号链接（结果最可靠，同时覆盖管理员与开发者模式两种授权），
// 并分别探测管理员状态和开发者模式开关，供前端给出针对性提示。
func (s *MklinkService) CheckPrivilege() PrivilegeStatus {
	status := PrivilegeStatus{}

	// 实测创建：临时目录里 mklink 一个文件符号链接
	if dir, err := os.MkdirTemp("", "fastmklink-check"); err == nil {
		defer os.RemoveAll(dir)
		target := filepath.Join(dir, "target.txt")
		link := filepath.Join(dir, "link.txt")
		if err := os.WriteFile(target, []byte("check"), 0644); err == nil {
			if err := newCommand("cmd", "/D", "/C", "mklink", link, target).Run(); err == nil {
				status.CanSymlink = true
			}
		}
	}

	// 管理员探测：whoami /groups 含高完整性级别 SID（S-1-16-12288）
	if out, err := newCommand("whoami", "/groups").Output(); err == nil {
		status.IsAdmin = strings.Contains(string(out), "S-1-16-12288")
	}

	// 开发者模式探测：注册表 AllowDevelopmentWithoutDevLicense = 0x1
	regOut, err := newCommand("reg", "query",
		`HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\AppModelUnlock`,
		"/v", "AllowDevelopmentWithoutDevLicense").Output()
	if err == nil && strings.Contains(string(regOut), "0x1") {
		status.DevMode = true
	}

	return status
}

// RestartAsAdmin 以管理员身份重新启动本程序（弹出 UAC 确认），成功后退出当前实例。
func (s *MklinkService) RestartAsAdmin() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := newCommand("powershell", "-NoProfile", "-Command",
		fmt.Sprintf("Start-Process -FilePath '%s' -Verb RunAs", exe)).Run(); err != nil {
		return fmt.Errorf("启动管理员实例失败（可能取消了 UAC 确认）：%w", err)
	}
	// 给新实例一点启动时间，再退出当前窗口
	go func() {
		time.Sleep(400 * time.Millisecond)
		if app := application.Get(); app != nil {
			app.Quit()
		}
	}()
	return nil
}

// --- 自定义配色 CSS ---

const maxThemeCSSSize = 512 * 1024 // 0.5 MB

func themeCSSPath() (string, error) {
	dir, err := historyDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "theme.css"), nil
}

// readThemeCSSFile 读取 CSS 文本，非 UTF-8 时按 GBK 回退解码。
func readThemeCSSFile(path string) (string, error) {
	st, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("文件不存在：%s", path)
	}
	if st.Size() > maxThemeCSSSize {
		return "", fmt.Errorf("文件过大（超过 %d KB）", maxThemeCSSSize/1024)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) {
		if decoded, e := simplifiedchinese.GBK.NewDecoder().Bytes(data); e == nil {
			data = decoded
		}
	}
	return string(data), nil
}

// PickCSSFile 打开文件对话框选择配色 CSS 文件，返回所选路径（取消返回空串）。
func (s *MklinkService) PickCSSFile() string {
	app := application.Get()
	if app == nil {
		return ""
	}
	paths := selectPaths(app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:                "选择配色 CSS 文件",
		ButtonText:           "导入",
		CanChooseFiles:       true,
		CanChooseDirectories: false,
		CanCreateDirectories: false,
		Filters:              []application.FileFilter{{DisplayName: "CSS 样式表 (*.css)", Pattern: "*.css"}},
	}), false)
	if len(paths) == 0 {
		return ""
	}
	return paths[0]
}

// ImportThemeCSS 校验并把所选 CSS 复制为 %APPDATA%\fastMklink\theme.css 快照，
// 返回文件内容供前端注入；原文件之后被移动或删除都不影响已导入的配色。
func (s *MklinkService) ImportThemeCSS(sourcePath string) (string, error) {
	clean := normalizePath(sourcePath)
	if clean == "" || !strings.EqualFold(filepath.Ext(clean), ".css") {
		return "", errors.New("请选择 .css 文件")
	}
	content, err := readThemeCSSFile(clean)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(content) == "" {
		return "", errors.New("CSS 文件内容为空")
	}
	target, err := themeCSSPath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return "", err
	}
	if err := writeFileSync(target, []byte(content)); err != nil {
		return "", err
	}
	return content, nil
}

// ReadThemeCSS 读取已导入的 CSS 快照；不存在（未导入过）返回空串。
func (s *MklinkService) ReadThemeCSS() string {
	target, err := themeCSSPath()
	if err != nil {
		return ""
	}
	content, err := readThemeCSSFile(target)
	if err != nil {
		return ""
	}
	return content
}

// RemoveThemeCSS 删除已导入的 CSS 快照（恢复内置配色）。
func (s *MklinkService) RemoveThemeCSS() error {
	target, err := themeCSSPath()
	if err != nil {
		return err
	}
	if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// --- 内部实现 ---

func (s *MklinkService) createOne(req LinkRequest) LinkResult {
	target := normalizePath(req.Target)
	link := normalizePath(req.Link)
	linkType := normalizeLinkType(req.Type)

	result := LinkResult{Target: target, Link: link, Type: linkType}
	if target == "" || link == "" {
		result.Message = "请填写源路径和链接路径"
		return result
	}
	if strings.EqualFold(target, link) {
		result.Message = "链接路径不能与源路径相同"
		return result
	}

	targetInfo, err := os.Lstat(target)
	if err != nil {
		result.Message = "源路径不存在或无法访问：" + err.Error()
		return result
	}
	if _, err := os.Lstat(link); err == nil {
		result.Conflict = true
		result.Message = "链接名称已存在：" + filepath.Base(link)
		return result
	}

	parent := filepath.Dir(link)
	if parentInfo, err := os.Stat(parent); err != nil || !parentInfo.IsDir() {
		result.Message = "链接的存放目录不存在：" + parent
		return result
	}

	flag := ""
	typeName := "文件符号链接"
	switch linkType {
	case LinkTypeDirectory:
		flag = "/D"
		typeName = "目录符号链接"
	case LinkTypeJunction:
		flag = "/J"
		typeName = "目录联接"
	case LinkTypeHard:
		flag = "/H"
		typeName = "硬链接"
	}

	if (linkType == LinkTypeDirectory || linkType == LinkTypeJunction) && !targetInfo.IsDir() {
		result.Message = typeName + "只能指向文件夹，请切换链接类型或重新选择源路径"
		return result
	}
	if linkType == LinkTypeHard && targetInfo.IsDir() {
		result.Message = "硬链接只能指向文件，请切换链接类型或重新选择源路径"
		return result
	}
	if linkType == LinkTypeHard && filepath.VolumeName(target) != filepath.VolumeName(link) {
		result.Message = "硬链接要求源和目标位于同一个磁盘分区"
		return result
	}

	args := []string{"mklink"}
	if flag != "" {
		args = append(args, flag)
	}
	args = append(args, link, target)
	result.Command = formatCommand(args)

	// 直接把各参数交给 cmd.exe，Go 会为含空格的路径自动加引号。
	cmdArgs := []string{"/D", "/C", "mklink"}
	if flag != "" {
		cmdArgs = append(cmdArgs, flag)
	}
	cmdArgs = append(cmdArgs, link, target)
	rawOutput, err := newCommand("cmd", cmdArgs...).CombinedOutput()
	result.Output = decodeConsoleOutput(rawOutput)

	if err != nil {
		result.Message = "创建失败：" + firstMeaningfulLine(result.Output)
		if needsPrivilegeHint(result.Output) {
			result.Message += "。符号链接通常需要管理员权限或开启 Windows 开发者模式；目录联接(/J)和硬链接(/H)一般无需提权。"
		}
		s.addHistory(req, target, link, linkType, false, result.Message)
		return result
	}

	result.Success = true
	result.Message = "已创建" + typeName
	s.addHistory(req, target, link, linkType, true, result.Message)
	return result
}

func (s *MklinkService) addHistory(req LinkRequest, target, link, linkType string, success bool, message string) {
	s.ensureHistoryLoaded()
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := HistoryEntry{
		ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
		CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
		Target:    target,
		Link:      link,
		Type:      linkType,
		Success:   success,
		Message:   message,
	}
	s.history = append([]HistoryEntry{entry}, s.history...)
	if len(s.history) > 100 {
		s.history = s.history[:100]
	}
	s.saveHistoryLocked()
}

func (s *MklinkService) ensureHistoryLoaded() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loaded {
		return
	}
	s.loaded = true
	dir, err := historyDir()
	if err != nil {
		return
	}
	// 先读主文件；解析失败（如上次写入被中断导致损坏）时回退到备份文件。
	for _, name := range []string{"history.json", "history.json.bak"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		var entries []HistoryEntry
		if err := json.Unmarshal(data, &entries); err == nil {
			s.history = entries
			return
		}
	}
}

// saveHistoryLocked 原子写盘：先写临时文件并 fsync 落盘，确认成功后再
// rename 替换正式文件（Windows 上 Go 的 Rename 支持覆盖已存在文件）。
// 替换前把上一份合法内容保存为 .bak，任何一步失败都不会破坏已有历史。
// 调用方必须已持有 s.mu。
func (s *MklinkService) saveHistoryLocked() {
	dir, err := historyDir()
	if err != nil {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return
	}
	data, err := json.MarshalIndent(s.history, "", "  ")
	if err != nil {
		return
	}
	final := filepath.Join(dir, "history.json")
	tmp := final + ".tmp"
	if err := writeFileSync(tmp, data); err != nil {
		_ = os.Remove(tmp)
		return
	}
	if old, err := os.ReadFile(final); err == nil && json.Valid(old) {
		_ = writeFileSync(filepath.Join(dir, "history.json.bak"), old)
	}
	if err := os.Rename(tmp, final); err != nil {
		// 目标被其它进程占用时，删除后重试一次
		_ = os.Remove(final)
		if err2 := os.Rename(tmp, final); err2 != nil {
			_ = os.Remove(tmp)
		}
	}
}

// writeFileSync 写入并强制刷盘，防止进程崩溃留下半截文件。
func writeFileSync(path string, data []byte) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(data); err != nil {
		return err
	}
	return f.Sync()
}

func historyDir() (string, error) {
	if historyDirOverride != "" {
		return historyDirOverride, nil
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "fastMklink"), nil
}

// historyDirOverride 仅供测试注入临时目录。
var historyDirOverride string

func selectPaths(dialog *application.OpenFileDialogStruct, multiple bool) []string {
	if multiple {
		paths, err := dialog.PromptForMultipleSelection()
		if err != nil {
			return nil
		}
		return paths
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil || path == "" {
		return nil
	}
	return []string{path}
}

func dialogDirectory(path string) string {
	clean := normalizePath(path)
	if clean == "" {
		return ""
	}
	if st, err := os.Stat(clean); err == nil && !st.IsDir() {
		return filepath.Dir(clean)
	}
	return clean
}

func normalizePath(path string) string {
	path = strings.TrimSpace(path)
	path = strings.Trim(path, "\"")
	if path == "" {
		return ""
	}
	if abs, err := filepath.Abs(path); err == nil {
		return filepath.Clean(abs)
	}
	return filepath.Clean(path)
}

func normalizeLinkType(linkType string) string {
	switch strings.ToLower(strings.TrimSpace(linkType)) {
	case LinkTypeDirectory, "dir", "/d", "d":
		return LinkTypeDirectory
	case LinkTypeJunction, "j", "/j":
		return LinkTypeJunction
	case LinkTypeHard, "h", "/h":
		return LinkTypeHard
	default:
		return LinkTypeFile
	}
}

func formatCommand(args []string) string {
	quoted := make([]string, 0, len(args))
	for index, arg := range args {
		if index == 0 || strings.HasPrefix(arg, "/") {
			quoted = append(quoted, arg)
			continue
		}
		quoted = append(quoted, "\""+arg+"\"")
	}
	return strings.Join(quoted, " ")
}

// decodeConsoleOutput 把 cmd.exe 的本地编码输出转成 UTF-8。
func decodeConsoleOutput(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	if decoded, err := simplifiedchinese.GBK.NewDecoder().Bytes(raw); err == nil {
		return strings.TrimSpace(string(decoded))
	}
	return strings.TrimSpace(string(raw))
}

func firstMeaningfulLine(output string) string {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			return line
		}
	}
	return "未知错误"
}

// parseHexColor 支持 #RGB 与 #RRGGBB 两种写法。
func parseHexColor(hex string) (uint8, uint8, uint8, error) {
	value := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(hex), "#"))
	parse := func(part string) (uint8, error) {
		n, err := strconv.ParseUint(part, 16, 8)
		if err != nil {
			return 0, err
		}
		return uint8(n), nil
	}
	switch len(value) {
	case 3:
		r, err := parse(string(value[0]) + string(value[0]))
		if err != nil {
			return 0, 0, 0, err
		}
		g, err := parse(string(value[1]) + string(value[1]))
		if err != nil {
			return 0, 0, 0, err
		}
		b, err := parse(string(value[2]) + string(value[2]))
		if err != nil {
			return 0, 0, 0, err
		}
		return r, g, b, nil
	case 6:
		r, err := parse(value[0:2])
		if err != nil {
			return 0, 0, 0, err
		}
		g, err := parse(value[2:4])
		if err != nil {
			return 0, 0, 0, err
		}
		b, err := parse(value[3:6])
		if err != nil {
			return 0, 0, 0, err
		}
		return r, g, b, nil
	default:
		return 0, 0, 0, fmt.Errorf("无效的颜色值：%s", hex)
	}
}

func needsPrivilegeHint(output string) bool {
	lower := strings.ToLower(output)
	for _, keyword := range []string{"privilege", "denied", "权限", "拒绝"} {
		if strings.Contains(lower, keyword) {
			return true
		}
	}
	return false
}
