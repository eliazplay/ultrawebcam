# UltraWebcam Studio v0.4.0

Aplicacion nativa Windows x64 para usar Android por USB con scrcpy 3.3.4.
Perfil Redmi Note 12 Pro+ 5G probado en v0.3.0: ID 4, alta velocidad a 120 fps, salida limitada a 60 fps, 1920x1080, H.264, bitrate solicitado 25 Mbps.

## Uso
Extrae el ZIP completo. Conecta el telefono con depuracion USB autorizada y ejecuta UltraWebcam.exe. Pulsa Perfil Redmi 1080p60 e Iniciar. No abras la camara del telefono simultaneamente.
v0.4.0 incluye rotacion, espejo, ajustes persistentes, vista sin bordes y recuperacion experimental de captura. Para cambiar ajustes de video, detenga y reinicie la captura.

## OBS
Herramientas > Scripts > + > UltraWebcam-OBS.lua. Agregar fuente a escena activa. Ajusta la fuente al lienzo con Ctrl+F. Usa video 1920x1080, 60 FPS. Si falla la deteccion, agrega Captura de ventana manual y selecciona UltraWebcam Video. No minimices la vista de video.
El script ofrece filtros de OBS y controles de su camara virtual; no instala una camara virtual nativa propia. La calidad de captura de ventana depende del tamano de la vista. No hay vista previa embebida todavia.

## Compilacion
El EXE v0.4.0 se compila con Go para Windows x64 (main.go); app.py se conserva como prototipo anterior. El workflow empaqueta scrcpy y el script OBS.
La compilacion local del EXE y la sintaxis Lua se han comprobado, pero falta probar v0.4.0 en Windows y en OBS. El motor y perfil son los de la prueba anterior.
