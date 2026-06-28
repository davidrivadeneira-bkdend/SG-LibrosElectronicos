package models

import "errors"

// Struct.-
type Usuario struct {
	id          int
	nombre      string
	email       string
	tipoUsuario string
}

// Metodos.-
func (u Usuario) ID() int {
	return u.id
}

func (u Usuario) Nombre() string {
	return u.nombre
}

func (u Usuario) Email() string {
	return u.email
}

func (u Usuario) TipoUsuario() string {
	return u.tipoUsuario
}

// .- Setters
// Usuario
func (u *Usuario) SetNombre(nombre string) error {
	if nombre == "" {
		return errors.New("el nombre no puede estar vacío")
	}
	u.nombre = nombre
	return nil
}

// eMail
func (u *Usuario) SetEmail(email string) error {
	if email == "" {
		return errors.New("el email no puede estar vacío")
	}
	u.email = email
	return nil
}

// Tipo de Usuario
func (u *Usuario) SetTipoUsuario(tipo string) error {
	if tipo != "Estudiante" && tipo != "Premium" && tipo != "Administrador" {
		return errors.New("tipo de usuario inválido")
	}
	u.tipoUsuario = tipo
	return nil
}

// Contructor.-
func NewUsuario(id int, nombre string, email string, tipo string) (*Usuario, error) {
	u := &Usuario{id: id}

	if err := u.SetNombre(nombre); err != nil {
		return nil, err
	}

	if err := u.SetEmail(email); err != nil {
		return nil, err
	}

	if err := u.SetTipoUsuario(tipo); err != nil {
		return nil, err
	}

	return u, nil
}
