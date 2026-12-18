package main

// Trilingual suitcase-grid page (EN default, PT, ES). Every UI string
// comes from the embedded i18n JSON; preference saved in localStorage,
// English is the default with no saved choice.

const paginaHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1812 · Packing List Builder</title>
<style>
*{box-sizing:border-box}body{margin:0;background:radial-gradient(900px 500px at 88% -10%,#3d2a08 0,transparent 60%),radial-gradient(720px 440px at -12% 34%,#2c1e06 0,transparent 55%),#150f04;color:#fffbeb;font-family:system-ui,-apple-system,"Segoe UI",sans-serif}
.wrap{max-width:1180px;margin:0 auto;padding:22px 18px 42px}
header{display:flex;flex-wrap:wrap;gap:16px;align-items:flex-start;justify-content:space-between}
.brand{min-width:min(100%,340px);flex:1}
h1{margin:0;font-size:clamp(27px,5vw,43px);letter-spacing:-.02em}h1 .n{color:#fbbf24}
.sub{color:#d8c49a;max-width:640px;margin:7px 0 0;line-height:1.5}
.pill{display:inline-block;margin-top:11px;padding:4px 13px;border:1px solid #6b4e12;border-radius:999px;color:#fbbf24;font-size:12.5px;background:rgba(46,34,10,.72)}
.langs{display:flex;gap:6px;background:rgba(46,34,10,.72);border:1px solid #6b4e12;border-radius:999px;padding:5px;backdrop-filter:blur(8px)}
.langs button{border:0;background:transparent;color:#d8c49a;padding:7px 16px;border-radius:999px;font-weight:700;cursor:pointer;font-size:14px}
.langs button.on{background:#fbbf24;color:#2a1a02}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,195px),1fr));gap:14px;margin:24px 0 6px}
.stat{background:rgba(46,34,10,.72);border:1px solid #6b4e12;border-radius:20px;padding:16px 18px;backdrop-filter:blur(8px)}
.stat .v{font-size:clamp(26px,4vw,38px);font-weight:850;color:#fbbf24;line-height:1.05;overflow-wrap:anywhere}
.stat .k{color:#d8c49a;font-size:13px;margin-top:6px}
h2{font-size:20px;margin:28px 0 12px}
.panel{background:rgba(46,34,10,.72);border:1px solid #6b4e12;border-radius:20px;padding:18px;backdrop-filter:blur(8px)}
form{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,165px),1fr));gap:12px}
label{font-size:13px;color:#d8c49a;display:flex;flex-direction:column;gap:5px}
input,select{background:#1f1606;border:1px solid #6b4e12;border-radius:12px;color:#fffbeb;padding:10px 12px;font-size:15px;width:100%}
.check{flex-direction:row;align-items:center;gap:9px;padding-top:24px}.check input{width:auto}
.btn{background:#fbbf24;color:#2a1a02;border:0;border-radius:999px;padding:11px 22px;font-weight:800;cursor:pointer;font-size:15px}
.btn.ghost{background:transparent;color:#fbbf24;border:1px solid #fbbf24}
#result{margin-top:14px;white-space:pre-wrap;line-height:1.6}
.muted{color:#d8c49a}footer{margin-top:30px;color:#d8c49a;font-size:13px;line-height:1.65}
.badge{display:inline-block;padding:3px 11px;border-radius:999px;font-size:12px;font-weight:750;border:1px solid #6b4e12}
.meter{height:8px;border-radius:99px;background:rgba(255,255,255,.09);overflow:hidden}
.meter i{display:block;height:100%;border-radius:99px;background:linear-gradient(90deg,#d97706,#fbbf24)}
ul.rec{margin:8px 0;padding-left:20px;line-height:1.65}

.suitcase{background:linear-gradient(160deg,rgba(251,191,36,.12),rgba(255,255,255,.03));border:2px solid #6b4e12;border-radius:26px;padding:16px;position:relative}
.suitcase:before{content:"";position:absolute;top:-16px;left:50%;transform:translateX(-50%);width:150px;height:26px;border:3px solid #6b4e12;border-bottom:0;border-radius:16px 16px 0 0}
.compartments{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,250px),1fr));gap:13px;margin-top:8px}
.comp{background:rgba(20,14,4,.66);border:1px dashed #8a6414;border-radius:18px;padding:14px}
.comp h3{margin:0 0 4px;font-size:15px;color:#fbbf24}
.comp .cmeta{color:#d8c49a;font-size:12.5px;margin-bottom:10px}
.chips{display:flex;flex-wrap:wrap;gap:7px}
.chip{border:1px solid #6b4e12;background:rgba(251,191,36,.1);color:#fffbeb;border-radius:999px;padding:6px 12px;font-size:13px;cursor:pointer}
.chip b{color:#fbbf24}
.chip.packed{opacity:.45;text-decoration:line-through}
.packbar{margin-top:14px}

</style>
</head>
<body>
<div class="wrap">
<header>
  <div class="brand">
    <h1><span class="n">ARA 1812</span> · <span data-i18n="title"></span></h1>
    <p class="sub" data-i18n="subtitle"></p>
    <span class="pill" data-i18n="pill"></span>
  </div>
  <nav class="langs" aria-label="Language">
    <button type="button" data-lang="en">EN</button>
    <button type="button" data-lang="pt">PT</button>
    <button type="button" data-lang="es">ES</button>
  </nav>
</header>
<section class="stats" id="stats"></section>
<h2 data-i18n="heroTitle"></h2>
<div id="hero"><p class="muted" data-i18n="loading"></p></div>
<p><button class="btn ghost" id="reload" type="button" data-i18n="loadDemo"></button></p>
<h2 data-i18n="notesTitle"></h2>
<div class="panel" id="notes"></div>
<h2 data-i18n="formTitle"></h2>
<div class="panel">
  <p class="muted" data-i18n="formHint"></p>
  <form id="form">
    <label><span data-i18n="fTrip"></span><select id="f-trip">
      <option value="beach" data-i18n="trip_beach"></option>
      <option value="business" data-i18n="trip_business"></option>
      <option value="hiking" data-i18n="trip_hiking"></option>
      <option value="city" data-i18n="trip_city"></option>
      <option value="ski" data-i18n="trip_ski"></option></select></label>
    <label><span data-i18n="fDays"></span><input id="f-days" type="number" step="1" value="7"></label>
    <label><span data-i18n="fTempMin"></span><input id="f-tmin" type="number" step="any" value="22"></label>
    <label><span data-i18n="fTempMax"></span><input id="f-tmax" type="number" step="any" value="31"></label>
    <label><span data-i18n="fRain"></span><input id="f-rain" type="number" step="any" value="20"></label>
    <label class="check"><input id="f-laundry" type="checkbox"><span data-i18n="fLaundry"></span></label>
    <label class="check"><input id="f-carryon" type="checkbox" checked><span data-i18n="fCarryOn"></span></label>
    <label><span>&nbsp;</span><button class="btn" type="submit" data-i18n="run"></button></label>
  </form>
  <div id="result" aria-live="polite"></div>
</div>
<footer><p data-i18n="limits"></p><p data-i18n="footer"></p></footer>
</div>
<script id="i18n-data" type="application/json">{"en": {"title": "Packing List Builder", "subtitle": "Suitcase compartments packed by trip type, weather and duration — quantities, weight and volume on your machine only.", "pill": "Suitcase grid compartments · local only", "heroTitle": "Suitcase compartments", "notesTitle": "Packing notes", "formTitle": "Build your list", "formHint": "Pick trip type, days and weather; the list is built locally, nothing leaves this machine. Tap an item to mark it packed.", "loadDemo": "Reload demo list", "loading": "Loading demo list…", "run": "Build list", "result": "Result", "error": "Could not build. Check the values and try again.", "limits": "Honest limits: quantities, weights and volumes are rules of thumb over the trip details you provide. Airline baggage rules, liquid limits and destination requirements vary — always confirm with your carrier and official sources. Demo trip is fictional.", "footer": "ARA 1812 · runs only on 127.0.0.1 · no account, no telemetry, no external network.", "totalItems": "Items (units)", "distinct": "Distinct items", "weight": "Estimated weight", "volume": "Estimated volume", "packed": "packed", "warnings": "Warnings", "noWarnings": "No warnings: the bag looks balanced.", "recs": "Recommendations", "fTrip": "Trip type", "fDays": "Days", "fTempMin": "Min temp (°C)", "fTempMax": "Max temp (°C)", "fRain": "Rain chance (%)", "fLaundry": "Laundry available", "fCarryOn": "Carry-on only", "trip_beach": "Beach", "trip_business": "Business", "trip_hiking": "Hiking", "trip_city": "City", "trip_ski": "Ski / snow", "cat_clothing": "Clothing", "cat_gear": "Gear", "cat_documents": "Documents & money", "cat_electronics": "Electronics", "cat_health": "Health & hygiene", "warn_overweight_carryon": "Over a typical 10 kg carry-on limit.", "warn_heavy_bag": "Heavy bag — check your checked-baggage allowance.", "warn_rain_expected": "Rain likely: rain gear is on the list.", "warn_cold_snap": "Cold weather: thermal layers are on the list.", "warn_sun_strong": "Strong sun: protection is on the list.", "rec_weigh_bag": "Weigh the packed bag before leaving.", "rec_liquids_rule": "Keep liquids in a clear 1 L bag for security.", "rec_wear_heaviest": "Wear the heaviest shoes and coat on travel day.", "rec_documents_copy": "Keep a photo copy of documents on your phone.", "rec_laundry_plan": "Laundry planned: fewer clothes, one mid-trip wash.", "item_tops": "Tops / t-shirts", "item_underwear": "Underwear", "item_socks": "Socks", "item_bottoms": "Bottoms", "item_sleepwear": "Sleepwear", "item_extra_shoes": "Extra shoes", "item_swimwear": "Swimwear", "item_sunscreen": "Sunscreen", "item_hat": "Hat / cap", "item_sunglasses": "Sunglasses", "item_beach_towel": "Beach towel", "item_sandals": "Sandals", "item_dry_bag": "Dry bag", "item_formal_outfit": "Formal outfit", "item_dress_shoes": "Dress shoes", "item_laptop": "Laptop + charger", "item_hiking_boots": "Hiking boots", "item_backpack": "Backpack", "item_headlamp": "Headlamp", "item_trekking_poles": "Trekking poles", "item_daypack": "Daypack", "item_ski_set": "Ski jacket + pants", "item_goggles": "Ski goggles", "item_thermal_layer": "Thermal layer", "item_warm_coat": "Warm coat", "item_gloves": "Gloves", "item_beanie": "Beanie", "item_light_jacket": "Light jacket", "item_sweater": "Sweater", "item_rain_jacket": "Rain jacket", "item_umbrella": "Umbrella", "item_passport": "Passport / ID", "item_payment_card": "Payment card + cash", "item_phone_charger": "Phone charger", "item_power_bank": "Power bank", "item_earphones": "Earphones", "item_toiletries": "Toiletries kit", "item_toothbrush": "Toothbrush + paste", "item_medication": "Medication", "item_water_bottle": "Reusable bottle", "item_laundry_bag": "Laundry bag"}, "pt": {"title": "Montador de Lista de Bagagem", "subtitle": "Compartimentos da mala montados por tipo de viagem, clima e duração — quantidades, peso e volume só na sua máquina.", "pill": "Compartimentos da mala · só local", "heroTitle": "Compartimentos da mala", "notesTitle": "Notas da bagagem", "formTitle": "Monte sua lista", "formHint": "Escolha tipo de viagem, dias e clima; a lista é montada localmente, nada sai desta máquina. Toque num item para marcar como guardado.", "loadDemo": "Recarregar lista da demo", "loading": "Carregando lista da demo…", "run": "Montar lista", "result": "Resultado", "error": "Não foi possível montar. Confira os valores e tente de novo.", "limits": "Limites honestos: quantidades, pesos e volumes são regras práticas sobre os detalhes que você fornece. Regras de bagagem, limites de líquidos e exigências do destino variam — confirme sempre com sua companhia e fontes oficiais. A viagem da demo é fictícia.", "footer": "ARA 1812 · roda só em 127.0.0.1 · sem conta, sem telemetria, sem rede externa.", "totalItems": "Itens (unidades)", "distinct": "Itens distintos", "weight": "Peso estimado", "volume": "Volume estimado", "packed": "guardados", "warnings": "Alertas", "noWarnings": "Sem alertas: a mala parece equilibrada.", "recs": "Recomendações", "fTrip": "Tipo de viagem", "fDays": "Dias", "fTempMin": "Temp. mínima (°C)", "fTempMax": "Temp. máxima (°C)", "fRain": "Chance de chuva (%)", "fLaundry": "Lavanderia disponível", "fCarryOn": "Só bagagem de mão", "trip_beach": "Praia", "trip_business": "Trabalho", "trip_hiking": "Trilha", "trip_city": "Cidade", "trip_ski": "Esqui / neve", "cat_clothing": "Roupas", "cat_gear": "Equipamento", "cat_documents": "Documentos e dinheiro", "cat_electronics": "Eletrônicos", "cat_health": "Saúde e higiene", "warn_overweight_carryon": "Acima do limite típico de 10 kg da bagagem de mão.", "warn_heavy_bag": "Mala pesada — confira sua franquia despachada.", "warn_rain_expected": "Chuva provável: itens de chuva estão na lista.", "warn_cold_snap": "Frio: camadas térmicas estão na lista.", "warn_sun_strong": "Sol forte: proteção está na lista.", "rec_weigh_bag": "Pese a mala pronta antes de sair.", "rec_liquids_rule": "Líquidos num saco transparente de 1 L para a segurança.", "rec_wear_heaviest": "Use o sapato e o casaco mais pesados no dia da viagem.", "rec_documents_copy": "Guarde foto dos documentos no celular.", "rec_laundry_plan": "Lavanderia planejada: menos roupas, uma lavagem no meio.", "item_tops": "Partes de cima / camisetas", "item_underwear": "Roupa íntima", "item_socks": "Meias", "item_bottoms": "Partes de baixo", "item_sleepwear": "Pijama", "item_extra_shoes": "Sapato extra", "item_swimwear": "Roupa de banho", "item_sunscreen": "Protetor solar", "item_hat": "Chapéu / boné", "item_sunglasses": "Óculos de sol", "item_beach_towel": "Toalha de praia", "item_sandals": "Sandálias", "item_dry_bag": "Saco impermeável", "item_formal_outfit": "Roupa formal", "item_dress_shoes": "Sapato social", "item_laptop": "Notebook + carregador", "item_hiking_boots": "Botas de trilha", "item_backpack": "Mochila", "item_headlamp": "Lanterna de cabeça", "item_trekking_poles": "Bastões de trilha", "item_daypack": "Mochila de dia", "item_ski_set": "Jaqueta + calça de esqui", "item_goggles": "Óculos de esqui", "item_thermal_layer": "Camada térmica", "item_warm_coat": "Casaco quente", "item_gloves": "Luvas", "item_beanie": "Gorro", "item_light_jacket": "Jaqueta leve", "item_sweater": "Suéter", "item_rain_jacket": "Capa de chuva", "item_umbrella": "Guarda-chuva", "item_passport": "Passaporte / documento", "item_payment_card": "Cartão + dinheiro", "item_phone_charger": "Carregador do celular", "item_power_bank": "Bateria externa", "item_earphones": "Fones de ouvido", "item_toiletries": "Kit de higiene", "item_toothbrush": "Escova + pasta", "item_medication": "Medicamentos", "item_water_bottle": "Garrafa reutilizável", "item_laundry_bag": "Saco de roupa suja"}, "es": {"title": "Creador de Lista de Equipaje", "subtitle": "Compartimentos de la maleta armados por tipo de viaje, clima y duración — cantidades, peso y volumen solo en tu máquina.", "pill": "Compartimentos de la maleta · solo local", "heroTitle": "Compartimentos de la maleta", "notesTitle": "Notas del equipaje", "formTitle": "Arma tu lista", "formHint": "Elige tipo de viaje, días y clima; la lista se arma localmente, nada sale de esta máquina. Toca un ítem para marcarlo guardado.", "loadDemo": "Recargar lista de la demo", "loading": "Cargando lista de la demo…", "run": "Armar lista", "result": "Resultado", "error": "No se pudo armar. Revisa los valores e inténtalo de nuevo.", "limits": "Límites honestos: cantidades, pesos y volúmenes son reglas prácticas sobre los detalles que tú proporcionas. Las reglas de equipaje, límites de líquidos y requisitos del destino varían — confirma siempre con tu aerolínea y fuentes oficiales. El viaje de la demo es ficticio.", "footer": "ARA 1812 · funciona solo en 127.0.0.1 · sin cuenta, sin telemetría, sin red externa.", "totalItems": "Ítems (unidades)", "distinct": "Ítems distintos", "weight": "Peso estimado", "volume": "Volumen estimado", "packed": "guardados", "warnings": "Alertas", "noWarnings": "Sin alertas: la maleta parece equilibrada.", "recs": "Recomendaciones", "fTrip": "Tipo de viaje", "fDays": "Días", "fTempMin": "Temp. mínima (°C)", "fTempMax": "Temp. máxima (°C)", "fRain": "Prob. de lluvia (%)", "fLaundry": "Lavandería disponible", "fCarryOn": "Solo equipaje de mano", "trip_beach": "Playa", "trip_business": "Trabajo", "trip_hiking": "Senderismo", "trip_city": "Ciudad", "trip_ski": "Esquí / nieve", "cat_clothing": "Ropa", "cat_gear": "Equipo", "cat_documents": "Documentos y dinero", "cat_electronics": "Electrónica", "cat_health": "Salud e higiene", "warn_overweight_carryon": "Sobre el límite típico de 10 kg del equipaje de mano.", "warn_heavy_bag": "Maleta pesada — revisa tu franquicia facturada.", "warn_rain_expected": "Lluvia probable: el equipo de lluvia está en la lista.", "warn_cold_snap": "Frío: las capas térmicas están en la lista.", "warn_sun_strong": "Sol fuerte: la protección está en la lista.", "rec_weigh_bag": "Pesa la maleta lista antes de salir.", "rec_liquids_rule": "Líquidos en una bolsa transparente de 1 L para seguridad.", "rec_wear_heaviest": "Usa los zapatos y el abrigo más pesados el día del viaje.", "rec_documents_copy": "Guarda una foto de los documentos en tu teléfono.", "rec_laundry_plan": "Lavandería planificada: menos ropa, un lavado a mitad de viaje.", "item_tops": "Partes de arriba / camisetas", "item_underwear": "Ropa interior", "item_socks": "Calcetines", "item_bottoms": "Partes de abajo", "item_sleepwear": "Pijama", "item_extra_shoes": "Zapatos extra", "item_swimwear": "Traje de baño", "item_sunscreen": "Protector solar", "item_hat": "Sombrero / gorra", "item_sunglasses": "Gafas de sol", "item_beach_towel": "Toalla de playa", "item_sandals": "Sandalias", "item_dry_bag": "Bolsa impermeable", "item_formal_outfit": "Ropa formal", "item_dress_shoes": "Zapatos de vestir", "item_laptop": "Portátil + cargador", "item_hiking_boots": "Botas de senderismo", "item_backpack": "Mochila", "item_headlamp": "Linterna frontal", "item_trekking_poles": "Bastones de senderismo", "item_daypack": "Mochila de día", "item_ski_set": "Chaqueta + pantalón de esquí", "item_goggles": "Gafas de esquí", "item_thermal_layer": "Capa térmica", "item_warm_coat": "Abrigo cálido", "item_gloves": "Guantes", "item_beanie": "Gorro", "item_light_jacket": "Chaqueta ligera", "item_sweater": "Suéter", "item_rain_jacket": "Chaqueta de lluvia", "item_umbrella": "Paraguas", "item_passport": "Pasaporte / documento", "item_payment_card": "Tarjeta + efectivo", "item_phone_charger": "Cargador del teléfono", "item_power_bank": "Batería externa", "item_earphones": "Auriculares", "item_toiletries": "Kit de aseo", "item_toothbrush": "Cepillo + pasta", "item_medication": "Medicamentos", "item_water_bottle": "Botella reutilizable", "item_laundry_bag": "Bolsa de ropa sucia"}}</script>
<script>
var I18N = JSON.parse(document.getElementById("i18n-data").textContent);
var lang = localStorage.getItem("ara1812-lang") || "en";
if (!I18N[lang]) lang = "en";
var demo = null;
function t(k){ return I18N[lang][k] || k; }
function esc(s){ return String(s).replace(/[&<>"']/g, function(c){ return {"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]; }); }
function stat(v,k){ return '<div class="stat"><div class="v">'+v+'</div><div class="k">'+k+'</div></div>'; }
function fmtMin(m){ var h=Math.floor(m/60), r=m%60; return h>0 ? h+"h"+(r?(" "+r+"m"):"") : r+"m"; }
function render(){
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.title = "ARA 1812 \u00b7 " + t("title");
  document.querySelectorAll("[data-i18n]").forEach(function(el){ el.textContent = t(el.getAttribute("data-i18n")); });
  document.querySelectorAll("[data-lang]").forEach(function(b){ b.classList.toggle("on", b.getAttribute("data-lang") === lang); });
  if (demo) renderDemo(demo);
}

var packed = {};
function renderDemo(d){
  var s = d.summary;
  var packedCount = d.items.filter(function(it){ return packed[it.code]; }).length;
  document.getElementById("stats").innerHTML =
    stat(s.totalUnits, t("totalItems")) + stat(s.distinctItems, t("distinct")) +
    stat(s.totalWeightKg.toFixed(1) + " kg", t("weight")) + stat(s.totalVolumeLiters.toFixed(1) + " L", t("volume"));
  var cats = [];
  d.items.forEach(function(it){ if (cats.indexOf(it.category) < 0) cats.push(it.category); });
  document.getElementById("hero").innerHTML = '<div class="suitcase"><div class="compartments">' +
    cats.map(function(cat){
      var items = d.items.filter(function(it){ return it.category === cat; });
      var kg = items.reduce(function(a, it){ return a + it.weightGrams * it.qty; }, 0) / 1000;
      return '<section class="comp"><h3>' + t("cat_" + cat) + '</h3><div class="cmeta">' +
        items.length + " \u00b7 " + kg.toFixed(1) + ' kg</div><div class="chips">' +
        items.map(function(it){
          return '<button type="button" class="chip' + (packed[it.code] ? " packed" : "") +
            '" data-code="' + it.code + '">' + t("item_" + it.code) + " <b>\u00d7" + it.qty + "</b></button>";
        }).join("") + "</div></section>";
    }).join("") + '</div><div class="packbar"><div class="muted">' + packedCount + "/" +
    s.distinctItems + " " + t("packed") + '</div><div class="meter"><i style="width:' +
    (s.distinctItems ? (100 * packedCount / s.distinctItems).toFixed(1) : 0) + '%"></i></div></div></div>';
  document.querySelectorAll(".chip").forEach(function(ch){
    ch.addEventListener("click", function(){
      var code = ch.getAttribute("data-code");
      packed[code] = !packed[code];
      render();
    });
  });
  var warn = s.warnings.length
    ? s.warnings.map(function(w){ return "<li>" + t("warn_" + w) + "</li>"; }).join("")
    : "<li>" + t("noWarnings") + "</li>";
  document.getElementById("notes").innerHTML =
    '<div class="muted">' + t("trip_" + d.input.tripType) + " \u00b7 " + d.input.days + "d \u00b7 " +
    d.input.tempMinC + "\u2013" + d.input.tempMaxC + "\u00b0C</div>" +
    "<h3>" + t("warnings") + '</h3><ul class="rec">' + warn + "</ul>" +
    "<h3>" + t("recs") + '</h3><ul class="rec">' +
    s.recommendations.map(function(r){ return "<li>" + t("rec_" + r) + "</li>"; }).join("") + "</ul>";
}
function buildPayload(){
  var num = function(id){ return parseFloat(document.getElementById(id).value); };
  return { tripType: document.getElementById("f-trip").value, days: num("f-days"),
    tempMinC: num("f-tmin"), tempMaxC: num("f-tmax"), rainChancePct: num("f-rain"),
    laundry: document.getElementById("f-laundry").checked,
    carryOnOnly: document.getElementById("f-carryon").checked };
}
function summarize(d){
  return d.summary.totalUnits + " " + t("totalItems").toLowerCase() + " \u00b7 " +
    d.summary.totalWeightKg.toFixed(1) + " kg \u00b7 " + d.summary.totalVolumeLiters.toFixed(1) + " L";
}

function loadDemo(){
  fetch("/api/demo").then(function(r){ return r.json(); }).then(function(d){ demo = d; render(); })
    .catch(function(){ document.getElementById("hero").innerHTML = '<p class="muted">' + t("error") + '</p>'; });
}
document.querySelectorAll("[data-lang]").forEach(function(b){
  b.addEventListener("click", function(){ lang = b.getAttribute("data-lang"); localStorage.setItem("ara1812-lang", lang); render(); });
});
document.getElementById("reload").addEventListener("click", loadDemo);
document.getElementById("form").addEventListener("submit", function(ev){
  ev.preventDefault();
  var payload = buildPayload();
  fetch("/api/build", { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(payload) })
    .then(function(r){ return r.json().then(function(d){ if (!r.ok) throw new Error(d.error || "error"); return d; }); })
    .then(function(d){ demo = d; render(); document.getElementById("result").textContent = t("result") + ": " + summarize(d); })
    .catch(function(){ document.getElementById("result").textContent = t("error"); });
});
render(); loadDemo();
</script>
</body>
</html>
`
