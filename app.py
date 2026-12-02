import re
import sys
import subprocess
import threading
import queue
from pathlib import Path
import tkinter as tk
from tkinter import ttk, messagebox

BASE = Path(sys.executable).parent if getattr(sys, 'frozen', False) else Path(__file__).parent
VENDOR = BASE / "scrcpy"
if not VENDOR.exists():
    VENDOR = BASE / "vendor" / "scrcpy"
ADB = VENDOR / "adb.exe"
SCRCPY = VENDOR / "scrcpy.exe"
root = tk.Tk()
root.title("UltraWebcam v0.3.0 | USB Camera")
root.geometry("780x660")
root.configure(bg="#171b24")
style = ttk.Style(root)
style.theme_use("clam")
style.configure("TFrame", background="#171b24")
style.configure("TLabel", background="#171b24", foreground="#e7edf7")
style.configure("TButton", padding=8)
frame = ttk.Frame(root, padding=20)
frame.pack(fill="both", expand=True)
ttk.Label(frame, text="UltraWebcam", font=("Segoe UI", 26, "bold")).pack(anchor="w")
ttk.Label(frame, text="Camara Android por USB | Vista previa para OBS").pack(anchor="w", pady=(0,12))
device = tk.StringVar()
resolution = tk.StringVar(value="1920x1080")
fps = tk.StringVar(value="60")
codec = tk.StringVar(value="h264")
bitrate = tk.StringVar(value="25M")
camera = tk.StringVar(value="4")
high_speed = tk.BooleanVar(value=True)
def field(label, var, values):
    row = ttk.Frame(frame)
    row.pack(fill="x", pady=4)
    ttk.Label(row, text=label, width=19).pack(side="left")
    combo = ttk.Combobox(row, textvariable=var, values=values, state="readonly")
    combo.pack(side="left", fill="x", expand=True)
    return combo
devices = field("Dispositivo USB", device, [])
field("Resolucion solicitada", resolution, ["3840x2160","2560x1440","1920x1080","1280x720"])
field("FPS solicitados", fps, ["30","60"])
field("Codec", codec, ["h264","h265"])
field("Bitrate", bitrate, ["10M","15M","20M","25M","30M","40M","60M","80M"])
field("ID de camara", camera, ["0","1","2","3","4"])
row = ttk.Frame(frame)
row.pack(fill="x", pady=4)
check = ttk.Checkbutton(row, text="Alta velocidad (120 FPS de captura)", variable=high_speed)
check.pack(side="left")
def preset():
    resolution.set("1920x1080")
    fps.set("60")
    codec.set("h264")
    bitrate.set("25M")
    camera.set("4")
    high_speed.set(True)
ttk.Button(row,text="Perfil Redmi 1080p60",command=preset).pack(side="right")
status = tk.StringVar(value="Sin captura")
ttk.Label(frame,textvariable=status,font=("Segoe UI", 13, "bold")).pack(anchor="w",pady=4)
log = tk.Text(frame, height=9, bg="#10131a", fg="#d0dcec", wrap="word")
events = queue.Queue()
proc = None
def append(s):
    match = re.search(r"INFO:\s*(\d+) fps", s)
    if match:
        status.set("FPS mostrados: " + match.group(1))
    elif "Camera capture failed" in s:
        status.set("Error de captura en Android")
    elif "Proceso finalizado:" in s:
        status.set("Captura detenida")
    log.insert("end", s+"\n")
    if int(log.index("end-1c").split(".")[0]) > 1200:
        log.delete("1.0", "201.0")
    log.see("end")
def poll():
    while not events.empty():
        kind, data = events.get()
        if kind == "devices":
            devices["values"] = data
            device.set(device.get() if device.get() in data else (data[0] if data else ""))
            append("USB: "+(", ".join(data) if data else "Sin dispositivos autorizados"))
        else:
            append(data)
    root.after(100,poll)
def refresh():
    def work():
        try:
            out = subprocess.check_output([str(ADB),"devices","-l"],text=True,stderr=subprocess.STDOUT,timeout=15)
            serials = []
            for line in out.splitlines():
                parts = line.split()
                if len(parts) < 2 or parts[1] != "device":
                    continue
                if "usb:" in line or (":" not in parts[0] and not parts[0].startswith(("emulator-", "adb-"))):
                    serials.append(parts[0])
            if "unauthorized" in out:
                events.put(("log","Autoriza la depuracion USB en la pantalla del telefono."))
            events.put(("devices",serials))
            events.put(("log",out))
        except Exception as e:
            events.put(("log",str(e)))
    threading.Thread(target=work,daemon=True).start()
def launch(list_only=False):
    global proc
    if proc and proc.poll() is None:
        messagebox.showinfo("UltraWebcam","Deten la sesion actual primero.")
        return
    if not ADB.is_file() or not SCRCPY.is_file():
        messagebox.showerror("Dependencias","Falta la carpeta scrcpy junto al programa.")
        return
    if not device.get():
        messagebox.showwarning("USB","Conecta y autoriza el telefono.")
        return
    if not list_only and resolution.get() == "3840x2160" and fps.get() == "60":
        messagebox.showwarning("4K","Selecciona 30 FPS para 4K en el Redmi Note 12 Pro+.")
        return
    args = [str(SCRCPY), "-s", device.get()]
    if list_only:
        args += ["--list-camera-sizes"]
    else:
        if high_speed.get() and resolution.get() not in ("1920x1080", "1280x720"):
            messagebox.showwarning("Alta velocidad","Desactiva alta velocidad para esta resolucion.")
            return
        args += ["--video-source=camera","--camera-id="+camera.get(),"--camera-size="+resolution.get(),"--camera-fps="+("120" if high_speed.get() else fps.get()),"--video-codec="+codec.get(),"--video-bit-rate="+bitrate.get(),"--no-audio","--window-title=UltraWebcam Video","--no-control","--print-fps"]
        if high_speed.get():
            args += ["--camera-high-speed","--max-fps="+fps.get()]
        status.set("Iniciando captura...")
    try:
        proc = subprocess.Popen(args,cwd=VENDOR,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,errors="replace",creationflags=getattr(subprocess,"CREATE_NO_WINDOW",0))
        current = proc
        def read():
            for line in current.stdout:
                events.put(("log",line.rstrip()))
            events.put(("log","Proceso finalizado: "+str(current.wait())))
        threading.Thread(target=read,daemon=True).start()
    except Exception as e:
        append(str(e))
def stop():
    if proc and proc.poll() is None:
        proc.terminate()
buttons = ttk.Frame(frame)
buttons.pack(fill="x", pady=10)
for name, action in [("Detectar USB",refresh),("Listar camaras",lambda:launch(True)),("Iniciar",launch),("Detener",stop)]:
    ttk.Button(buttons,text=name,command=action).pack(side="left",padx=3)
log.pack(fill="both",expand=True)
def close():
    stop()
    root.destroy()
root.protocol("WM_DELETE_WINDOW",close)
poll()
refresh()
root.mainloop()
