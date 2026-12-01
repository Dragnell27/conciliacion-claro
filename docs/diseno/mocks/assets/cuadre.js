/* Cuadre: riel de navegación, tema claro/oscuro y calendario del mes. Solo para los mocks. */
(function () {
  var raiz = document.documentElement;
  var guardado = null;
  try { guardado = localStorage.getItem("cuadre-tema"); } catch (e) {}
  var oscuroSistema = window.matchMedia && matchMedia("(prefers-color-scheme: dark)").matches;
  var enUrl = (location.search.match(/tema=(claro|oscuro)/) || [])[1];
  raiz.setAttribute("data-tema", enUrl || guardado || (oscuroSistema ? "oscuro" : "claro"));

  var NAV = [
    ["index.html", "Inicio"],
    ["carga.html", "Cargas"],
    ["conciliacion.html", "Conciliación"],
    ["excepciones.html", "Excepciones", 3],
    ["aprobaciones.html", "Aprobaciones"],
    ["banco.html", "Bancos"]
  ];
  var MARCA = '<svg width="28" height="28" viewBox="0 0 28 28" aria-hidden="true"><rect x="1" y="1" width="26" height="26" rx="7" fill="none" stroke="currentColor" stroke-width="2"/><path d="M7 11h14M7 17h14" stroke="currentColor" stroke-width="2" stroke-linecap="round"/><path d="M10 22l3 3 6-8" stroke="#F2D13A" stroke-width="2.4" fill="none" stroke-linecap="round" stroke-linejoin="round" transform="translate(0,-6) scale(1)"/></svg>';

  function riel(pagina) {
    var links = NAV.map(function (n) {
      var actual = n[0] === pagina ? ' aria-current="page"' : "";
      var cont = n[2] ? '<span class="contador" aria-label="' + n[2] + ' abiertas">' + n[2] + "</span>" : "";
      return '<a href="' + n[0] + '"' + actual + "><span>" + n[1] + "</span>" + cont + "</a>";
    }).join("");
    return '<a class="saltar" href="#contenido">Saltar al contenido</a><aside class="riel"><div class="marca" translate="no">' + MARCA + 'Cuadre</div><nav aria-label="Principal">' + links +
      '</nav><div class="riel-pie"><div><strong>Analista de Tesorería</strong>Sesión activa</div>' +
      '<button class="btn-tema" type="button" id="tema"></button><a href="login.html" style="color:inherit">Cerrar sesión</a></div></aside>';
  }

  function etiquetaTema() {
    var b = document.getElementById("tema");
    if (b) b.textContent = raiz.getAttribute("data-tema") === "oscuro" ? "Cambiar a tema claro" : "Cambiar a tema oscuro";
  }

  document.addEventListener("DOMContentLoaded", function () {
    var main = document.querySelector("main[data-pagina]");
    if (main) {
      main.id = "contenido";
      var app = document.createElement("div");
      app.className = "app";
      app.innerHTML = riel(main.getAttribute("data-pagina"));
      main.parentNode.insertBefore(app, main);
      app.appendChild(main);
    }
    var b = document.getElementById("tema");
    if (b) b.addEventListener("click", function () {
      var nuevo = raiz.getAttribute("data-tema") === "oscuro" ? "claro" : "oscuro";
      raiz.setAttribute("data-tema", nuevo);
      try { localStorage.setItem("cuadre-tema", nuevo); } catch (e) {}
      etiquetaTema();
    });
    etiquetaTema();

    // Densidad de tablas
    document.querySelectorAll("[data-densidad-control] button").forEach(function (btn) {
      btn.addEventListener("click", function () {
        var v = btn.getAttribute("data-valor");
        raiz.setAttribute("data-densidad", v);
        btn.parentNode.querySelectorAll("button").forEach(function (o) { o.setAttribute("aria-pressed", o === btn ? "true" : "false"); });
      });
    });

    // Calendario de noviembre de 2026 (1 de noviembre cae domingo; semana desde el lunes)
    var el = document.getElementById("mes");
    if (el) {
      var estado = {};
      [4, 5, 9, 10, 11, 12, 16, 17, 18, 19, 26].forEach(function (d) { estado[d] = "ok"; });
      [1, 2, 3, 6, 7, 8, 13, 14, 15, 20, 21, 22, 23, 27, 28, 29].forEach(function (d) { estado[d] = "ajuste"; });
      [24, 25].forEach(function (d) { estado[d] = "exc"; });
      estado[30] = "proceso";
      var glifo = { ok: "✓", ajuste: "⇄", exc: "!", proceso: "◔" };
      var texto = { ok: "conciliado", ajuste: "agrupado o con ajuste", exc: "con excepción", proceso: "por conciliar" };
      var html = ["L", "M", "X", "J", "V", "S", "D"].map(function (s) { return '<div class="dia-sem" aria-hidden="true">' + s + "</div>"; }).join("");
      for (var v = 0; v < 6; v++) html += '<div class="celda vacio"></div>';
      for (var d = 1; d <= 30; d++) {
        var e = estado[d];
        html += '<div class="celda ' + e + (d === 30 ? " hoy" : "") + '" role="img" aria-label="Día ' + d + ", " + texto[e] + '"><i aria-hidden="true">' + glifo[e] + "</i><b>" + d + "</b></div>";
      }
      el.innerHTML = html;
    }
  });
})();
