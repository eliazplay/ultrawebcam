# UltraWebcam v0.3.0
Windows: camara Android por USB mediante ADB y scrcpy 3.3.4 (Android 12+).
## Perfil Redmi Note 12 Pro+ 5G
Probado por el usuario: camara ID 4, captura de alta velocidad a 120, salida limitada a 60 FPS, 1920x1080, H.264, bitrate solicitado 25 Mbps. El registro muestra principalmente 59–61 FPS. Estabilidad prolongada pendiente de confirmar.
## Uso
Activa depuracion USB, conecta un cable de datos y autoriza el PC. Descarga el ZIP de Actions, extrae y ejecuta UltraWebcam.exe. Selecciona dispositivo y pulsa Perfil Redmi 1080p60 e Iniciar. No abras la app Camara del telefono durante la captura.
Para 4K desactiva alta velocidad, selecciona 30 FPS y una camara compatible. El 4K se ha probado pero ha mostrado bloqueos.
En OBS agrega Captura de ventana y selecciona UltraWebcam Video. No hay camara virtual DirectShow propia todavia.
## Compilacion
Python 3.12, tkinter y PyInstaller. El workflow Windows incluye scrcpy. Si ejecutas app.py, coloca scrcpy en vendor/scrcpy o scrcpy junto al archivo.
