# UltraWebcam
Prototipo Windows para usar Android como cámara por USB mediante ADB y scrcpy (modo cámara, Android 12+). No requiere APK propio: scrcpy inicia su servidor temporal en el teléfono.
## Uso
Activa depuración USB, conecta un cable de datos y autoriza el PC. Descarga el ZIP de Actions, extrae y ejecuta UltraWebcam.exe. Selecciona dispositivo y resolución. En OBS añade Captura de ventana y selecciona UltraWebcam Video (recorta bordes si es necesario).
4K30 es una solicitud al dispositivo, no una garantía. Usa Listar cámaras para ver capacidades. Si falla, prueba 1080p30 o 1080p60. No hay cámara virtual DirectShow todavía. La captura de ventana no garantiza salida 4K nativa. No probado en el Redmi.
## Desarrollo
Python 3.12, tkinter, scrcpy 3.3.4 y PyInstaller. En Windows coloca la distribución de scrcpy en vendor/scrcpy o junto al ejecutable en scrcpy/. El workflow empaqueta ambas partes. Se conservan las licencias de la distribución original.
