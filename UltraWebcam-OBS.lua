local obs = obslua
local source_name = "UltraWebcam USB"
local values = {brightness=0,contrast=0,saturation=0,gamma=0,sharpness=0}
function script_description()
    return "UltraWebcam Studio 0.4.0\nInicia UltraWebcam antes de agregar la fuente. Usa captura de ventana de OBS, no un driver de camara propio. Ajusta el video de OBS a 1920x1080 y 60 FPS."
end
local function find_window()
    local props = obs.obs_get_source_properties("window_capture")
    if props == nil then return nil end
    local prop = obs.obs_properties_get(props, "window")
    local target = nil
    if prop ~= nil then
        for i=0,obs.obs_property_list_item_count(prop)-1 do
            local value = obs.obs_property_list_item_string(prop,i)
            if value and value:find("^UltraWebcam Video:") and value:lower():find("scrcpy.exe",1,true) then
                target=value
                break
            end
        end
    end
    obs.obs_properties_destroy(props)
    return target
end
local function add_source()
    local target = find_window()
    if not target then print("UltraWebcam: abre la vista de video; si no aparece, agrega Captura de ventana manualmente."); return false end
    local scene_source = obs.obs_frontend_get_current_scene()
    if not scene_source then print("UltraWebcam: no hay escena activa."); return false end
    local scene = obs.obs_scene_from_source(scene_source)
    local source = obs.obs_get_source_by_name(source_name)
    if source and obs.obs_source_get_unversioned_id(source) ~= "window_capture" then
        print("UltraWebcam: el nombre de fuente ya esta ocupado.")
        obs.obs_source_release(source)
        obs.obs_source_release(scene_source)
        return false
    end
    local data = obs.obs_data_create()
    obs.obs_data_set_string(data,"window",target)
    obs.obs_data_set_bool(data,"cursor",false)
    if source then obs.obs_source_update(source,data) else source=obs.obs_source_create("window_capture",source_name,data,nil) end
    obs.obs_data_release(data)
    if source and scene then
        if not obs.obs_scene_find_source(scene,source_name) then obs.obs_scene_add(scene,source) end
        print("UltraWebcam: fuente agregada. Ajusta al lienzo con Ctrl+F.")
    end
    if source then obs.obs_source_release(source) end
    obs.obs_source_release(scene_source)
    return false
end
local function update_filter(source,id,name,data)
    local filter = obs.obs_source_get_filter_by_name(source,name)
    if filter then
        if obs.obs_source_get_unversioned_id(filter)==id then obs.obs_source_update(filter,data) end
    else
        filter=obs.obs_source_create_private(id,name,data)
        if filter then obs.obs_source_filter_add(source,filter) end
    end
    if filter then obs.obs_source_release(filter) end
end
local function apply_filters()
    local source=obs.obs_get_source_by_name(source_name)
    if not source then print("UltraWebcam: agrega la fuente primero."); return false end
    if obs.obs_source_get_unversioned_id(source) ~= "window_capture" then obs.obs_source_release(source); return false end
    local data=obs.obs_data_create()
    for _,key in ipairs({"brightness","contrast","saturation","gamma"}) do obs.obs_data_set_double(data,key,values[key]) end
    update_filter(source,"color_filter","UltraWebcam Color",data)
    obs.obs_data_release(data)
    data=obs.obs_data_create()
    obs.obs_data_set_double(data,"sharpness",values.sharpness)
    update_filter(source,"sharpness_filter","UltraWebcam Nitidez",data)
    obs.obs_data_release(data)
    obs.obs_source_release(source)
    return false
end
local function start_virtual()
    if obs.obs_frontend_start_virtualcam then obs.obs_frontend_start_virtualcam() else print("Inicia la camara virtual desde Controles de OBS.") end
    return false
end
local function stop_virtual()
    if obs.obs_frontend_stop_virtualcam then obs.obs_frontend_stop_virtualcam() end
    return false
end
function script_update(settings)
    for key,_ in pairs(values) do values[key]=obs.obs_data_get_double(settings,key) end
end
function script_properties()
    local p=obs.obs_properties_create()
    obs.obs_properties_add_button(p,"add","Agregar fuente a la escena activa",add_source)
    obs.obs_properties_add_float_slider(p,"brightness","Brillo",-0.5,0.5,0.01)
    obs.obs_properties_add_float_slider(p,"contrast","Contraste",-1,1,0.01)
    obs.obs_properties_add_float_slider(p,"saturation","Saturacion",-1,2,0.01)
    obs.obs_properties_add_float_slider(p,"gamma","Gamma",-1,1,0.01)
    obs.obs_properties_add_float_slider(p,"sharpness","Nitidez",0,1,0.01)
    obs.obs_properties_add_button(p,"apply","Aplicar filtros a UltraWebcam",apply_filters)
    obs.obs_properties_add_button(p,"start_vcam","Iniciar camara virtual de OBS",start_virtual)
    obs.obs_properties_add_button(p,"stop_vcam","Detener camara virtual de OBS",stop_virtual)
    return p
end
