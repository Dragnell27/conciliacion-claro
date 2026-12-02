// Command seed crea un usuario (por defecto, administrador). La clave sale de CUADRE_ADMIN_PASSWORD;
// si no está definida, se genera una aleatoria y se muestra una sola vez.
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"flag"
	"fmt"
	"log"
	"os"

	"conciliacion-claro/backend/internal/audit"
	"conciliacion-claro/backend/internal/auth"
	"conciliacion-claro/backend/internal/config"
	"conciliacion-claro/backend/internal/db"
)

func main() {
	usuario := flag.String("usuario", "", "nombre de usuario (obligatorio: no hay cuentas por defecto)")
	rol := flag.String("rol", "administrador", "analista, jefa_tesoreria, gerente o administrador")
	nombre := flag.String("nombre", "Administrador", "nombre completo")
	flag.Parse()

	if *usuario == "" {
		log.Fatal("indica el usuario con -usuario: no se crean cuentas con nombre por defecto")
	}
	if !auth.RolValido(auth.Rol(*rol)) {
		log.Fatalf("rol desconocido: %q", *rol)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Migrate(cfg.MigracionURL); err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	clave, generada := os.Getenv("CUADRE_ADMIN_PASSWORD"), false
	if clave == "" {
		b := make([]byte, 15)
		if _, err := rand.Read(b); err != nil {
			log.Fatal(err)
		}
		clave, generada = base64.RawURLEncoding.EncodeToString(b), true
	}
	if err := auth.ValidarClave(clave); err != nil {
		log.Fatal(err)
	}
	hash, err := auth.HashClave(clave)
	if err != nil {
		log.Fatal(err)
	}

	var id string
	err = pool.QueryRow(ctx,
		`INSERT INTO usuarios (usuario, nombre, rol, hash_clave) VALUES ($1, $2, $4, $3)
		 ON CONFLICT (usuario) DO NOTHING RETURNING id::text`, *usuario, *nombre, hash, *rol).Scan(&id)
	if err != nil {
		log.Fatalf("el usuario %q ya existe o no se pudo crear: %v", *usuario, err)
	}
	if err := audit.Registrar(ctx, pool, audit.Evento{UsuarioID: &id, Accion: "usuario.sembrar", Entidad: "usuario", EntidadID: id, Despues: map[string]string{"usuario": *usuario, "rol": *rol}}); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Usuario %q creado con rol %s.\n", *usuario, *rol)
	if generada {
		fmt.Printf("Clave generada (se muestra una sola vez): %s\n", clave)
	}
}
