// Package auth reúne usuarios, roles, claves, sesiones y los middlewares de acceso.
package auth

// Rol identifica el perfil de un usuario.
type Rol string

const (
	RolAnalista      Rol = "analista"
	RolJefaTesoreria Rol = "jefa_tesoreria"
	RolGerente       Rol = "gerente"
	RolAdministrador Rol = "administrador"
)

// Permiso es una acción que el servidor autoriza. La interfaz solo oculta; decide el servidor.
type Permiso string

const (
	VerBancos     Permiso = "bancos.ver"
	EditarBancos  Permiso = "bancos.editar"
	VerAuditoria  Permiso = "auditoria.ver"
	GestionarUsrs Permiso = "usuarios.gestionar"
	VerCargas     Permiso = "cargas.ver"
	CargarFuentes Permiso = "cargas.cargar"

	VerConciliacion    Permiso = "conciliacion.ver"
	Conciliar          Permiso = "conciliacion.ejecutar"
	GestionarExcepcion Permiso = "excepciones.gestionar"
	RegistrarRetencion Permiso = "retenciones.registrar"
	EditarFeriados     Permiso = "feriados.editar"

	PrepararCierre Permiso = "cierre.preparar"
	AprobarCierre  Permiso = "cierre.aprobar"
	AnularCierre   Permiso = "cierre.anular"
)

// permisos es la matriz rol a permisos. Se deniega todo lo que no figure aquí.
// Las fases siguientes agregan aprobaciones; la matriz de firmantes definitiva está
// por confirmar con Claro (docs/CONTEXTO.md, sección 5).
// El administrador configura pero no opera: no carga fuentes, no concilia ni resuelve
// excepciones (segregación de funciones). La gerencia consulta.
var permisos = map[Rol][]Permiso{
	RolAnalista: {VerBancos, VerCargas, CargarFuentes, VerConciliacion, Conciliar, GestionarExcepcion, RegistrarRetencion, PrepararCierre},
	RolJefaTesoreria: {VerBancos, VerAuditoria, VerCargas, CargarFuentes, VerConciliacion, Conciliar, GestionarExcepcion,
		RegistrarRetencion, PrepararCierre, AprobarCierre, AnularCierre},
	RolGerente:       {VerBancos, VerAuditoria, VerCargas, VerConciliacion, AprobarCierre, AnularCierre},
	RolAdministrador: {VerBancos, EditarBancos, VerAuditoria, GestionarUsrs, VerCargas, VerConciliacion, EditarFeriados},
}

// RolValido indica si r es un rol conocido.
func RolValido(r Rol) bool {
	_, ok := permisos[r]
	return ok
}

// Puede indica si el rol tiene el permiso.
func (r Rol) Puede(p Permiso) bool {
	for _, x := range permisos[r] {
		if x == p {
			return true
		}
	}
	return false
}

// Permisos devuelve la lista de permisos del rol, para que la interfaz sepa qué mostrar.
func (r Rol) Permisos() []Permiso {
	return append([]Permiso{}, permisos[r]...)
}
