package main
import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)
var u = syscall.NewLazyDLL("user32.dll")
var k = syscall.NewLazyDLL("kernel32.dll")
var g = syscall.NewLazyDLL("gdi32.dll")
var create = u.NewProc("CreateWindowExW")
var def = u.NewProc("DefWindowProcW")
var send = u.NewProc("SendMessageW")
var set = u.NewProc("SetWindowTextW")
var post = u.NewProc("PostMessageW")
var mainWindow, logBox, status, devices, cam, res, fps, codec, rate, high uintptr
var vendor string
var orient, mirror, reconnect, borderless uintptr
var darkBrush, fieldBrush uintptr
var desired bool
var retries, zeroCount int
var lastArgs []string
var lastStart time.Time
var isCapture bool
var configPath string
const wmRetry = 0x8004
var resValues = []string{"1920x1080", "1280x720", "2560x1440", "3840x2160"}
var fpsValues = []string{"60", "30"}
var camValues = []string{"0", "1", "2", "3", "4"}
var codecValues = []string{"h264", "h265"}
var rateValues = []string{"15M", "25M", "30M", "40M", "60M", "80M"}
var rotationValues = []string{"0", "90", "180", "270"}
type settings struct {
	Camera, Resolution, FPS, Codec, Bitrate, Rotation string
	HighSpeed, Mirror, Reconnect, Borderless bool
}
func checked(h uintptr) bool { return call(send,h,0xf0,0,0)==1 }
func check(h uintptr,v bool) { var n uintptr; if v {n=1}; call(send,h,0xf1,n,0) }
func setChoice(h uintptr, vals []string, value string) { for i,v:=range vals { if v==value {selectIndex(h,i);return} } }
func saveSettings() { if configPath=="" {return}; v:=settings{choice(cam),choice(res),choice(fps),choice(codec),choice(rate),choice(orient),checked(high),checked(mirror),checked(reconnect),checked(borderless)}; b,e:=json.MarshalIndent(v,"","  "); if e==nil { _=os.MkdirAll(filepath.Dir(configPath),0700); if e=os.WriteFile(configPath,b,0600);e!=nil{log("No se guardaron ajustes: "+e.Error())} } }
func loadSettings() { b,e:=os.ReadFile(configPath); if e!=nil{return}; var v settings; if json.Unmarshal(b,&v)!=nil{return}; setChoice(cam,camValues,v.Camera);setChoice(res,resValues,v.Resolution);setChoice(fps,fpsValues,v.FPS);setChoice(codec,codecValues,v.Codec);setChoice(rate,rateValues,v.Bitrate);setChoice(orient,rotationValues,v.Rotation);check(high,v.HighSpeed);check(mirror,v.Mirror);check(reconnect,v.Reconnect);check(borderless,v.Borderless) }
var mu sync.Mutex
var current *exec.Cmd
var pending []string
var detected []string
var refreshBusy bool
var closing bool
const wmLog = 0x8001
const wmDevices = 0x8002
const wmDone = 0x8003
func ptr(s string) uintptr { p, _ := syscall.UTF16PtrFromString(s); return uintptr(unsafe.Pointer(p)) }
func call(p *syscall.LazyProc, args ...uintptr) uintptr { v, _, _ := p.Call(args...); return v }
func text(h uintptr, s string) { call(set, h, ptr(s)) }
func log(s string) {
	mu.Lock()
	pending = append(pending, s)
	mu.Unlock()
	call(post, mainWindow, wmLog, 0, 0)
}
func control(class, label string, style uintptr, x, y, w, h, id uintptr) uintptr {
	a := call(create, 0, ptr(class), ptr(label), style|0x50000000, x, y, w, h, mainWindow, id, 0, 0)
	call(send, a, 0x30, call(g.NewProc("GetStockObject"), 17), 1)
	return a
}
func label(s string, x, y, w uintptr) { control("STATIC", s, 0, x, y, w, 23, 0) }
func combo(x, y, w uintptr, values []string, sel int) uintptr {
	a := control("COMBOBOX", "", 0x00200003|0x00010000, x, y, w, 220, 0)
	for _, v := range values { call(send, a, 0x143, 0, ptr(v)) }
	call(send, a, 0x14e, uintptr(sel), 0)
	return a
}
func choice(h uintptr) string {
	i := call(send, h, 0x147, 0, 0)
	if i == ^uintptr(0) { return "" }
	n := call(send, h, 0x149, i, 0)
	if n > 4096 { return "" }
	b := make([]uint16, n+1)
	call(send, h, 0x148, i, uintptr(unsafe.Pointer(&b[0])))
	return syscall.UTF16ToString(b)
}
func button(s string, x, y, w, id uintptr) { control("BUTTON", s, 0x00010000, x, y, w, 30, id) }
func selectIndex(h uintptr, i int) { call(send, h, 0x14e, uintptr(i), 0) }
func preset() {
	selectIndex(cam, 4)
	selectIndex(res, 0)
	selectIndex(fps, 0)
	selectIndex(codec, 0)
	selectIndex(rate, 1)
	call(send, high, 0xf1, 1, 0)
	selectIndex(orient,0); check(mirror,false)
}
func refresh() {
	mu.Lock()
	if refreshBusy || closing { mu.Unlock(); return }
	refreshBusy = true
	mu.Unlock()
	go func() {
		ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second); defer cancel()
		cmd := exec.CommandContext(ctx,filepath.Join(vendor, "adb.exe"), "devices", "-l")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		b, err := cmd.CombinedOutput()
		var found []string
		if err != nil { log(fmt.Sprintf("ADB: %v", err)) }
		for _, line := range strings.Split(string(b), "\n") {
			p := strings.Fields(line)
			if len(p) > 1 && p[1] == "device" && (strings.Contains(line, "usb:") || (!strings.Contains(p[0], ":") && !strings.HasPrefix(p[0], "emulator-") && !strings.HasPrefix(p[0], "adb-"))) { found = append(found, p[0]) }
			if len(p) > 1 && p[1] == "unauthorized" { log("Autoriza la depuracion USB en tu telefono.") }
		}
		mu.Lock()
		detected = found
		refreshBusy = false
		mu.Unlock()
		log(string(b))
		call(post, mainWindow, wmDevices, 0, 0)
	}()
}
func start(list bool) {
	mu.Lock()
	busy := current != nil
	mu.Unlock()
	if busy || desired { log("Deten la captura antes de iniciar otra."); return }
	d := choice(devices)
	if d == "" { log("Conecta el telefono y pulsa Detectar USB."); return }
	args := []string{"-s", d}
	if list { args = append(args, "--list-camera-sizes") } else {
		r, f := choice(res), choice(fps)
		hs := call(send, high, 0xf0, 0, 0) == 1
		if hs && r != "1920x1080" && r != "1280x720" { log("Alta velocidad solo para 1080p o 720p."); return }
		if !hs && f == "60" { log("El Redmi anuncia hasta 30 FPS en modo normal. Usa alta velocidad."); return }
		capture := f
		if hs { capture = "120" }
		args = append(args, "--video-source=camera", "--camera-id="+choice(cam), "--camera-size="+r, "--camera-fps="+capture, "--video-codec="+choice(codec), "--video-bit-rate="+choice(rate), "--no-audio", "--window-title=UltraWebcam Video", "--no-control", "--print-fps")
		if hs { args = append(args, "--camera-high-speed", "--max-fps="+f) }
		rotation := choice(orient)
		if checked(mirror) { rotation="flip"+rotation }
		if rotation!="0" {args=append(args,"--display-orientation="+rotation)}
		if checked(borderless) {args=append(args,"--window-borderless")}
		args=append(args,"--no-downsize-on-error")
		saveSettings()
	}
	desired=!list; retries=0; lastArgs=append([]string(nil),args...)
	launch(args,!list)
}
func launch(args []string,capture bool) {
	isCapture=capture; zeroCount=0; lastStart=time.Now()
	cmd := exec.Command(filepath.Join(vendor, "scrcpy.exe"), args...)
	cmd.Dir = vendor
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	pipe, err := cmd.StdoutPipe()
	if err != nil { log(err.Error()); desired=false; return }
	cmd.Stderr = cmd.Stdout
	if err = cmd.Start(); err != nil { log(err.Error()); desired=false; return }
	mu.Lock()
	current = cmd
	mu.Unlock()
	text(status, "Iniciando...")
	log("scrcpy " + strings.Join(args, " "))
	go func() {
		s := bufio.NewScanner(pipe)
		s.Buffer(make([]byte, 4096), 1024*1024)
		for s.Scan() { log(s.Text()) }
		err := cmd.Wait()
		mu.Lock()
		if current == cmd { current = nil }
		mu.Unlock()
		if err != nil { log("Proceso finalizado: " + err.Error()) }
		var failed uintptr
		if err != nil { failed=1 }
		call(post, mainWindow, wmDone, failed, 0)
	}()
}
func stop() { desired=false; text(status,"Deteniendo captura..."); killCapture() }
func killCapture() {
	mu.Lock()
	c := current
	mu.Unlock()
	if c != nil && c.Process != nil { _ = c.Process.Kill() }
}
func wnd(h, msg, w, l uintptr) uintptr {
	switch msg {
	case 0x111:
		switch w & 0xffff {
		case 101: refresh()
		case 102: start(true)
		case 103: start(false)
		case 104: stop()
		case 105: preset()
		case 106: saveSettings(); log("Ajustes guardados.")
		case 107:
			call(u.NewProc("MessageBoxW"),h,ptr("En OBS: Herramientas > Scripts > + > UltraWebcam-OBS.lua. Inicia la captura, pulsa Agregar fuente en el script y ajusta el lienzo a 1920x1080, 60 FPS. Puedes iniciar la camara virtual de OBS. No es un driver propio."),ptr("Integracion OBS"),0x40)
		}
		return 0
	case 0x0138, 0x0133, 0x0135:
		call(g.NewProc("SetTextColor"),w,0x00EEE8DE)
		if msg==0x0138 { call(g.NewProc("SetBkColor"),w,0x002A211B);return darkBrush }
		call(g.NewProc("SetBkColor"),w,0x00382D25)
		return fieldBrush
	case wmRetry:
		mu.Lock(); idle:=current==nil; mu.Unlock()
		if desired && !closing && idle {launch(lastArgs,true)}
		return 0
	case wmLog:
		mu.Lock()
		lines := pending
		pending = nil
		mu.Unlock()
		for _, s := range lines {
			if strings.Contains(s, " fps") && strings.HasPrefix(s, "INFO:") {
				text(status, "CAPTURA | "+strings.TrimSpace(strings.TrimPrefix(s, "INFO:")))
				if strings.Contains(s,"INFO: 0 fps") { zeroCount++ } else {zeroCount=0}
				if desired && isCapture && checked(reconnect) && zeroCount>=5 {zeroCount=0;log("Sin fotogramas durante 5 segundos; recuperando captura.");killCapture()}
			}
			if strings.Contains(s, "Camera capture failed") || strings.Contains(s, "CAMERA_IN_USE") { text(status, "Error de camara Android; detenga y reinicie.") }
			n := call(send, logBox, 0x000e, 0, 0)
			if n > 60000 {
				call(send, logBox, 0xb1, 0, 20000)
				call(send, logBox, 0xc2, 0, ptr(""))
				n = call(send, logBox, 0x000e, 0, 0)
			}
			call(send, logBox, 0xb1, n, n)
			call(send, logBox, 0xc2, 0, ptr(strings.TrimRight(s, "\r\n")+"\r\n"))
			call(send, logBox, 0xb7, 0, 0)
		}
		return 0
	case wmDevices:
		old := choice(devices)
		mu.Lock()
		ds := append([]string(nil), detected...)
		mu.Unlock()
		call(send, devices, 0x14b, 0, 0)
		index := 0
		for i, s := range ds {
			call(send, devices, 0x143, 0, ptr(s))
			if s == old { index = i }
		}
		if len(ds) > 0 { selectIndex(devices, index) }
		return 0
	case wmDone:
		mu.Lock()
		busy := current != nil
		mu.Unlock()
		if !busy {
			if desired && w==1 && isCapture && checked(reconnect) && retries<3 && !closing {
				if time.Since(lastStart)>2*time.Minute {retries=0}
				retries++;text(status,fmt.Sprintf("Reconectando (%d/3)...",retries)); time.AfterFunc(3*time.Second,func(){call(post,mainWindow,wmRetry,0,0)})
			} else { desired=false; text(status,"Captura detenida") }
		}
		return 0
	case 0x10:
		saveSettings()
		mu.Lock()
		closing = true
		mu.Unlock()
		stop()
		call(u.NewProc("DestroyWindow"), h)
		return 0
	case 2:
		call(u.NewProc("PostQuitMessage"), 0)
		return 0
	}
	return call(def, h, msg, w, l)
}
type wc struct {
	style uint32
	wndproc uintptr
	clsExtra, winExtra int32
	instance, icon, cursor, background, menu, class uintptr
}
type msg struct {
	hwnd uintptr
	message uint32
	wparam, lparam uintptr
	time uint32
	x, y int32
	private uint32
}
func main() {
	runtime.LockOSThread()
	if d,e:=os.UserConfigDir();e==nil{configPath=filepath.Join(d,"UltraWebcam","settings.json")}
	darkBrush=call(g.NewProc("CreateSolidBrush"),0x002A211B);fieldBrush=call(g.NewProc("CreateSolidBrush"),0x00382D25)
	exe, _ := os.Executable()
	vendor = filepath.Join(filepath.Dir(exe), "scrcpy")
	if _, e := os.Stat(filepath.Join(vendor, "scrcpy.exe")); e != nil {
		call(u.NewProc("MessageBoxW"), 0, ptr("Falta la carpeta scrcpy. Extrae el ZIP completo."), ptr("UltraWebcam"), 0x10)
		return
	}
	instance := call(k.NewProc("GetModuleHandleW"), 0)
	class := ptr("UltraWebcamNative")
	c := wc{wndproc: syscall.NewCallback(wnd), instance: instance, cursor: call(u.NewProc("LoadCursorW"), 0, 32512), background: darkBrush, class: class}
	call(u.NewProc("RegisterClassW"), uintptr(unsafe.Pointer(&c)))
	mainWindow = call(create, 0, class, ptr("UltraWebcam v0.4.0 - Studio"), 0x00ca0000, 100, 100, 790, 760, 0, 0, instance, 0)
	if mainWindow == 0 { return }
	label("ULTRAWEBCAM STUDIO   /   USB CAMERA", 20, 12, 710)
	label("Dispositivo USB", 20, 50, 175)
	devices = combo(195, 48, 500, nil, 0)
	label("ID de camara", 20, 86, 175)
	cam = combo(195, 84, 150, camValues, 4)
	label("Resolucion", 20, 122, 175)
	res = combo(195, 120, 150, resValues, 0)
	label("FPS de salida", 20, 158, 175)
	fps = combo(195, 156, 150, fpsValues, 0)
	label("Codec", 380, 86, 100)
	codec = combo(485, 84, 210, codecValues, 0)
	label("Bitrate", 380, 122, 100)
	rate = combo(485, 120, 210, rateValues, 1)
	high = control("BUTTON", "Alta velocidad (120 FPS de captura)", 0x00010003, 380, 155, 315, 30, 0)
	call(send, high, 0xf1, 1, 0)
	button("Perfil Redmi 1080p60", 20, 198, 205, 105)
	button("Detectar USB", 232, 198, 115, 101)
	button("Listar camaras", 354, 198, 120, 102)
	button("Iniciar", 481, 198, 102, 103)
	button("Detener", 590, 198, 105, 104)
	label("Rotacion",20,240,100)
	orient=combo(120,238,100,rotationValues,0)
	mirror=control("BUTTON","Espejo",0x00010003,235,237,130,26,0)
	borderless=control("BUTTON","Vista sin bordes",0x00010003,380,237,185,26,0)
	reconnect=control("BUTTON","Recuperacion automatica",0x00010003,20,274,260,26,0)
	check(reconnect,true);check(borderless,true)
	button("Guardar ajustes",380,273,150,106)
	button("Guia OBS",545,273,150,107)
	status = control("STATIC", "Sin captura", 0, 20, 318, 675, 25, 0)
	label("OBS: usa UltraWebcam-OBS.lua o Captura de ventana", 20, 349, 710)
	logBox = control("EDIT", "", 0x00200000|0x00800000|0x00000800|0x00000004|0x00000040, 20, 380, 715, 285, 0)
	loadSettings()
	call(u.NewProc("ShowWindow"), mainWindow, 5)
	call(u.NewProc("UpdateWindow"), mainWindow)
	refresh()
	var m msg
	for {
		r := call(u.NewProc("GetMessageW"), uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if r == 0 || r == ^uintptr(0) { break }
		call(u.NewProc("TranslateMessage"), uintptr(unsafe.Pointer(&m)))
		call(u.NewProc("DispatchMessageW"), uintptr(unsafe.Pointer(&m)))
	}
}
