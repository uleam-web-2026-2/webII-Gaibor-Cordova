const API_URL = window.location.hostname === "localhost" || window.location.hostname === "127.0.0.1"
  ? "http://localhost:3000"
  : "https://equiprent-api.onrender.com";

let estadoApp = {
  token: localStorage.getItem("equiprent_token") || "",
  usuario: null,
  alquileres: [],
  ws: null,
  cuponActivo: ""
};

// 1. Detección de parámetro ?ref= para campaña y cupón automático
(function detectarCampana() {
  const params = new URLSearchParams(window.location.search);
  const ref = params.get("ref");
  if (ref) {
    estadoApp.cuponActivo = "BIENVENIDA";
    const banner = document.getElementById("banner-cupon");
    const origen = document.getElementById("ref-origen");
    const inputCupon = document.getElementById("pago-cupon");
    banner.classList.remove("oculto");
    origen.textContent = `Origen: ${ref}`;
    if (inputCupon) inputCupon.value = "BIENVENIDA";
  }
})();

function decodificarJWT(token) {
  try {
    const payload = token.split(".")[1];
    return JSON.parse(atob(payload.replace(/-/g, "+").replace(/_/g, "/")));
  } catch {
    return null;
  }
}

function mostrarVista(idVista) {
  ["vista-login", "vista-panel", "vista-privacidad"].forEach(id => {
    document.getElementById(id).classList.toggle("oculto", id !== idVista);
  });
}

// Navegación Aviso de Privacidad
document.getElementById("btn-nav-privacidad").addEventListener("click", () => mostrarVista("vista-privacidad"));
document.getElementById("link-privacidad-registro").addEventListener("click", (e) => {
  e.preventDefault();
  mostrarVista("vista-privacidad");
});
document.getElementById("btn-volver-privacidad").addEventListener("click", () => {
  mostrarVista(estadoApp.token ? "vista-panel" : "vista-login");
});
document.getElementById("btn-nav-app").addEventListener("click", () => mostrarVista("vista-panel"));

// Demos rápidas de acceso
document.getElementById("btn-demo-ana").addEventListener("click", () => {
  document.getElementById("login-usuario").value = "ana";
  document.getElementById("login-clave").value = "ana-2026";
});
document.getElementById("btn-demo-luis").addEventListener("click", () => {
  document.getElementById("login-usuario").value = "luis";
  document.getElementById("login-clave").value = "luis-2026";
});

// Inicio de sesión
document.getElementById("form-login").addEventListener("submit", async (e) => {
  e.preventDefault();
  const msg = document.getElementById("login-estado");
  msg.className = "status-msg";
  msg.textContent = "Iniciando sesión...";

  const usuario = document.getElementById("login-usuario").value.trim();
  const clave = document.getElementById("login-clave").value;

  try {
    const resp = await fetch(`${API_URL}/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ usuario, clave })
    });
    const data = await resp.json();
    if (!resp.ok) {
      msg.className = "status-msg err";
      msg.textContent = data.error || "Usuario o contraseña incorrectos.";
      return;
    }
    estadoApp.token = data.token;
    localStorage.setItem("equiprent_token", data.token);
    iniciarSesionActiva();
  } catch {
    msg.className = "status-msg err";
    msg.textContent = "No se pudo conectar con el servidor de EquipRent.";
  }
});

document.getElementById("btn-salir").addEventListener("click", () => {
  localStorage.removeItem("equiprent_token");
  estadoApp.token = "";
  estadoApp.usuario = null;
  if (estadoApp.ws) estadoApp.ws.close();
  document.getElementById("usuario-badge").classList.add("oculto");
  document.getElementById("btn-salir").classList.add("oculto");
  document.getElementById("btn-nav-app").classList.add("oculto");
  mostrarVista("vista-login");
});

function iniciarSesionActiva() {
  const claims = decodificarJWT(estadoApp.token);
  if (!claims) return;
  estadoApp.usuario = claims;

  const badge = document.getElementById("usuario-badge");
  badge.textContent = `${claims.nombre} (${claims.rol})`;
  badge.classList.remove("oculto");
  document.getElementById("btn-salir").classList.remove("oculto");
  document.getElementById("btn-nav-app").classList.remove("oculto");

  const esOperario = claims.rol === "operario";
  document.getElementById("tab-btn-reportes").classList.toggle("oculto", !esOperario);
  document.getElementById("card-crear-alquiler").classList.toggle("oculto", esOperario);
  document.getElementById("card-pagar-alquiler").classList.toggle("oculto", esOperario);

  // Fecha por defecto mañana
  const manana = new Date(Date.now() + 86400000).toISOString().slice(0, 16);
  document.getElementById("alq-fecha-fin").value = manana;

  mostrarVista("vista-panel");
  cargarAlquileres();
  conectarWebSocket();
}

// Pestañas
document.querySelectorAll(".tab").forEach(btn => {
  btn.addEventListener("click", () => {
    document.querySelectorAll(".tab").forEach(t => t.classList.remove("active"));
    document.querySelectorAll(".tab-content").forEach(c => c.classList.add("oculto"));
    btn.classList.add("active");
    document.getElementById(btn.dataset.tab).classList.remove("oculto");
  });
});

// WebSocket en tiempo real
function conectarWebSocket() {
  if (!estadoApp.token) return;
  if (estadoApp.ws) estadoApp.ws.close();

  const wsBase = API_URL.replace(/^http/, "ws");
  const ws = new WebSocket(`${wsBase}/ws?token=${encodeURIComponent(estadoApp.token)}`);
  const pill = document.getElementById("ws-indicador");

  ws.onopen = () => {
    pill.textContent = "WS: conectado en vivo";
    pill.classList.add("online");
  };
  ws.onclose = () => {
    pill.textContent = "WS: desconectado";
    pill.classList.remove("online");
  };
  ws.onmessage = () => {
    cargarAlquileres();
  };
  estadoApp.ws = ws;
}

// Cargar alquileres
document.getElementById("btn-recargar-alq").addEventListener("click", cargarAlquileres);

async function cargarAlquileres() {
  const estadoEl = document.getElementById("alq-lista-estado");
  const tabla = document.getElementById("tabla-alquileres");
  const tbody = document.getElementById("tbody-alquileres");
  const selectPago = document.getElementById("pago-alquiler-id");

  estadoEl.className = "status-msg";
  estadoEl.textContent = "Cargando alquileres...";

  try {
    const resp = await fetch(`${API_URL}/alquileres`, {
      headers: { Authorization: `Bearer ${estadoApp.token}` }
    });
    if (!resp.ok) throw new Error("Error al consultar alquileres");
    const lista = await resp.json();
    estadoApp.alquileres = Array.isArray(lista) ? lista : [];

    if (estadoApp.alquileres.length === 0) {
      tabla.classList.add("oculto");
      estadoEl.textContent = "No hay alquileres registrados todavía.";
      selectPago.innerHTML = `<option value="">Sin alquileres reservados</option>`;
      actualizarResumenDescuento();
      return;
    }

    estadoEl.textContent = "";
    tabla.classList.remove("oculto");
    const esOperario = estadoApp.usuario?.rol === "operario";

    tbody.innerHTML = estadoApp.alquileres.map(a => `
      <tr>
        <td>#${a.id}</td>
        <td>Usuario ${a.usuario_id}</td>
        <td>Evento #${a.evento_id}</td>
        <td>$${Number(a.total).toFixed(2)}</td>
        <td><strong>${a.estado}</strong></td>
        <td>
          ${esOperario && a.estado === "Cotizacion"
            ? `<button type="button" class="btn-primary" onclick="cambiarEstado(${a.id}, 'Reservado')">Aprobar reserva</button>`
            : esOperario && a.estado === "Pagado"
            ? `<button type="button" class="btn-sec" onclick="cambiarEstado(${a.id}, 'En Curso')">Entregar equipos</button>`
            : "—"}
        </td>
      </tr>
    `).join("");

    const reservados = estadoApp.alquileres.filter(a => a.estado === "Reservado");
    if (reservados.length === 0) {
      selectPago.innerHTML = `<option value="">No tienes alquileres en estado Reservado</option>`;
    } else {
      selectPago.innerHTML = reservados.map(a =>
        `<option value="${a.id}" data-total="${a.total}">Alquiler #${a.id} — $${Number(a.total).toFixed(2)}</option>`
      ).join("");
    }
    actualizarResumenDescuento();
  } catch {
    tabla.classList.add("oculto");
    estadoEl.className = "status-msg err";
    estadoEl.textContent = "No se pudieron cargar los alquileres. Intenta nuevamente.";
  }
}

window.cambiarEstado = async function(id, nuevoEstado) {
  try {
    const resp = await fetch(`${API_URL}/alquileres/${id}/estado`, {
      method: "PATCH",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${estadoApp.token}`
      },
      body: JSON.stringify({ estado: nuevoEstado })
    });
    if (!resp.ok) {
      const err = await resp.json();
      alert(err.error || "No se pudo cambiar el estado");
      return;
    }
    cargarAlquileres();
  } catch {
    alert("Error de red al cambiar estado");
  }
};

// Crear alquiler
document.getElementById("form-alquiler").addEventListener("submit", async (e) => {
  e.preventDefault();
  const msg = document.getElementById("alq-crear-msg");
  msg.className = "status-msg";
  msg.textContent = "Creando cotización...";

  const payload = {
    usuario_id: estadoApp.usuario.usuario_id,
    evento_id: Number(document.getElementById("alq-evento").value),
    total: Number(document.getElementById("alq-total").value),
    fecha_fin: new Date(document.getElementById("alq-fecha-fin").value).toISOString()
  };

  try {
    const resp = await fetch(`${API_URL}/alquileres`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${estadoApp.token}`
      },
      body: JSON.stringify(payload)
    });
    const data = await resp.json();
    if (!resp.ok) {
      msg.className = "status-msg err";
      msg.textContent = data.error || "No se pudo crear la cotización.";
      return;
    }
    msg.className = "status-msg ok";
    msg.textContent = `Cotización #${data.id} creada. Espera aprobación del operario para pagar.`;
    cargarAlquileres();
  } catch {
    msg.className = "status-msg err";
    msg.textContent = "Error de conexión al crear la cotización.";
  }
});

// Cálculo visual del cupón antes y después
document.getElementById("pago-alquiler-id").addEventListener("change", actualizarResumenDescuento);
document.getElementById("pago-cupon").addEventListener("input", actualizarResumenDescuento);

function actualizarResumenDescuento() {
  const select = document.getElementById("pago-alquiler-id");
  const box = document.getElementById("resumen-descuento");
  const opcion = select.options[select.selectedIndex];
  if (!opcion || !opcion.dataset.total) {
    box.textContent = "Selecciona un alquiler reservado para calcular el monto.";
    return;
  }
  const total = Number(opcion.dataset.total);
  const cupon = document.getElementById("pago-cupon").value.trim().toUpperCase();
  if (cupon === "BIENVENIDA") {
    const final = (total * 0.8).toFixed(2);
    box.innerHTML = `Precio original: <s>$${total.toFixed(2)}</s> → <strong>Total con cupón BIENVENIDA (20%): $${final}</strong>`;
  } else {
    box.innerHTML = `Total a pagar: <strong>$${total.toFixed(2)}</strong> (escribe <code>BIENVENIDA</code> para aplicar 20% de descuento)`;
  }
}

// Enviar pago asíncrono
document.getElementById("form-pago").addEventListener("submit", async (e) => {
  e.preventDefault();
  const msg = document.getElementById("pago-msg");
  const id = document.getElementById("pago-alquiler-id").value;
  if (!id) {
    msg.className = "status-msg err";
    msg.textContent = "No hay ningún alquiler reservado seleccionado.";
    return;
  }

  msg.className = "status-msg";
  msg.textContent = "Enviando solicitud de pago...";

  try {
    const resp = await fetch(`${API_URL}/alquileres/${id}/pago`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${estadoApp.token}`
      },
      body: JSON.stringify({
        tarjeta: document.getElementById("pago-tarjeta").value.trim(),
        cupon: document.getElementById("pago-cupon").value.trim()
      })
    });
    const data = await resp.json();
    if (!resp.ok) {
      msg.className = "status-msg err";
      msg.textContent = data.error || "No se pudo iniciar el pago.";
      return;
    }
    msg.className = "status-msg ok";
    msg.textContent = `Pago registrado en estado "${data.estado}". Esperando confirmación del servicio de pagos...`;
    setTimeout(cargarAlquileres, 2500);
    setTimeout(cargarAlquileres, 5000);
  } catch {
    msg.className = "status-msg err";
    msg.textContent = "Error al comunicarse con la API de pagos.";
  }
});

// Asistente de IA
document.getElementById("form-ia").addEventListener("submit", async (e) => {
  e.preventDefault();
  const estadoEl = document.getElementById("ia-estado");
  const box = document.getElementById("ia-resultado");
  box.classList.add("oculto");
  estadoEl.className = "status-msg";
  estadoEl.textContent = "Consultando recomendación con IA...";

  try {
    const resp = await fetch(`${API_URL}/ia/recomendar`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${estadoApp.token}`
      },
      body: JSON.stringify({
        tipo_evento: document.getElementById("ia-tipo").value.trim(),
        asistentes: Number(document.getElementById("ia-asistentes").value),
        dias: Number(document.getElementById("ia-dias").value),
        presupuesto: Number(document.getElementById("ia-presupuesto").value),
        descripcion: document.getElementById("ia-descripcion").value.trim()
      })
    });
    const data = await resp.json();
    if (!resp.ok) {
      estadoEl.className = "status-msg err";
      estadoEl.textContent = data.error || "El asistente de IA no está disponible en este momento.";
      return;
    }
    estadoEl.textContent = "";
    box.classList.remove("oculto");
    box.innerHTML = `
      <p><strong>Resumen:</strong> ${data.resumen}</p>
      <ul>
        ${(data.equipos || []).map(eq => `<li>${eq.cantidad}x ${eq.nombre} ($${eq.tarifa_diaria}/día) — Subtotal: $${eq.subtotal}</li>`).join("")}
      </ul>
      <p><strong>Total estimado:</strong> $${data.total_estimado}</p>
      <p class="muted"><strong>Consejo:</strong> ${data.consejo}</p>
    `;
  } catch {
    estadoEl.className = "status-msg err";
    estadoEl.textContent = "No se pudo conectar con el servicio de recomendación.";
  }
});

// Reportes GraphQL (Operario)
document.getElementById("btn-cargar-graphql").addEventListener("click", async () => {
  const estadoEl = document.getElementById("gql-estado");
  estadoEl.className = "status-msg";
  estadoEl.textContent = "Ejecutando consulta GraphQL...";

  const query = `{
    reporteIngresos { estado cantidad totalRecaudado }
    equiposMasAlquilados { equipo vecesAlquilado ingresosTotales }
  }`;

  try {
    const resp = await fetch(`${API_URL}/graphql`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${estadoApp.token}`
      },
      body: JSON.stringify({ query })
    });
    const json = await resp.json();
    if (!resp.ok || json.errors) {
      estadoEl.className = "status-msg err";
      estadoEl.textContent = json.errors?.[0]?.message || "Error consultando reportes.";
      return;
    }
    estadoEl.className = "status-msg ok";
    estadoEl.textContent = "Reportes actualizados correctamente.";

    const ingresos = json.data?.reporteIngresos || [];
    document.getElementById("gql-ingresos").innerHTML = ingresos.length === 0
      ? "<p class='muted'>Sin registros.</p>"
      : `<table><thead><tr><th>Estado</th><th>Cantidad</th><th>Total</th></tr></thead><tbody>` +
        ingresos.map(i => `<tr><td>${i.estado}</td><td>${i.cantidad}</td><td>$${Number(i.totalRecaudado).toFixed(2)}</td></tr>`).join("") +
        `</tbody></table>`;

    const equipos = json.data?.equiposMasAlquilados || [];
    document.getElementById("gql-equipos").innerHTML = equipos.length === 0
      ? "<p class='muted'>Sin equipos alquilados aún.</p>"
      : `<table><thead><tr><th>Equipo</th><th>Veces</th><th>Ingresos</th></tr></thead><tbody>` +
        equipos.map(eq => `<tr><td>${eq.equipo}</td><td>${eq.vecesAlquilado}</td><td>$${Number(eq.ingresosTotales).toFixed(2)}</td></tr>`).join("") +
        `</tbody></table>`;
  } catch {
    estadoEl.className = "status-msg err";
    estadoEl.textContent = "Error de conexión al consultar GraphQL.";
  }
});

if (estadoApp.token) {
  iniciarSesionActiva();
}