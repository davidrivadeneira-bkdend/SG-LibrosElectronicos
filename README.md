# Sistema de Gestión de Biblioteca Digital

## Objetivo del Programa

Este proyecto es un Sistema de Gestión de Biblioteca Digital desarrollado en el lenguaje de programación Go (Golang), utilizando SQLite como sistema gestor de base de datos relacional embebido. Su propósito principal es permitir la administración y consulta de libros electrónicos mediante servicios web REST, aplicando conceptos fundamentales de programación orientada a objetos, serialización de datos, arquitectura por capas y persistencia de información.

---

## Funcionalidades Principales

| Funcionalidad                | Descripción                                                                               |
| ---------------------------- | ----------------------------------------------------------------------------------------- |
| Registro de libros           | Permite agregar nuevos libros al sistema mediante solicitudes HTTP POST utilizando JSON.  |
| Consulta de inventario       | Permite obtener todos los libros almacenados en la base de datos mediante servicios REST. |
| Actualización de información | Permite modificar la información de libros existentes mediante solicitudes PUT.           |
| Eliminación de registros     | Permite eliminar libros del sistema mediante solicitudes DELETE.                          |
| Filtros especializados       | Permite consultar libros por categoría, disponibilidad e ISBN.                            |
| API REST                     | Implementación de nueve servicios web utilizando HTTP y JSON.                             |
| Persistencia de datos        | La información permanece almacenada en SQLite incluso después de reiniciar el servidor.   |
| Arquitectura por capas       | Separación entre modelos, servicios, handlers, rutas y acceso a datos.                    |

---

## Servicios Web Implementados

| Método HTTP | Endpoint                          | Descripción                                   |
| ----------- | --------------------------------- | --------------------------------------------- |
| GET         | `/libros`                         | Obtiene todos los libros registrados          |
| GET         | `/libros/id?id=1`                 | Obtiene un libro específico por ID            |
| POST        | `/libros/crear`                   | Registra un nuevo libro                       |
| PUT         | `/libros/actualizar?id=1`         | Actualiza la información de un libro          |
| DELETE      | `/libros/eliminar?id=1`           | Elimina un libro                              |
| GET         | `/libros/disponibles`             | Obtiene únicamente los libros disponibles     |
| GET         | `/libros/categoria?id=4`          | Obtiene libros pertenecientes a una categoría |
| GET         | `/libros/isbn?isbn=9780134527338` | Busca un libro mediante su ISBN               |
| GET         | `/categorias`                     | Obtiene todas las categorías disponibles      |

---

## Tecnologías Utilizadas

* Go 1.25+
* SQLite
* JSON
* HTTP
* REST API
* `net/http`
* `database/sql`
* `modernc.org/sqlite`
* Git y GitHub

---

## Requisitos Previos

* Go instalado (versión 1.25 o superior)
* Git instalado (opcional)
* GoLand o cualquier editor compatible con Go

---

## Instrucciones de Instalación y Ejecución

### 1. Clonar el repositorio

```bash
git clone https://github.com/tu-usuario/cyber_biblio_base.git
cd cyber_biblio_base
```

### 2. Descargar dependencias

```bash
go mod tidy
```

### 3. Ejecutar el programa

```bash
go run main.go
```

El servidor iniciará en:

```text
http://localhost:8081
```

---

## Base de Datos

El sistema utiliza SQLite como base de datos local embebida.

Las tablas son creadas automáticamente durante la inicialización del programa:

### Tabla libros

```sql
CREATE TABLE libros (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    titulo TEXT NOT NULL,
    autor TEXT NOT NULL,
    isbn TEXT,
    anio_publicacion INTEGER,
    tamano_mb REAL,
    disponible BOOLEAN,
    categoria_id INTEGER
);
```

### Tabla categorias

```sql
CREATE TABLE categorias (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    nombre TEXT NOT NULL,
    descripcion TEXT
);
```

---

## Estructura del Proyecto

```text
cyber_biblio_base/
│
├── database/
│   └── database.go
│
├── handlers/
│   └── libro_handler.go
│
├── models/
│   ├── libro.go
│   └── categoria.go
│
├── routers/
│   └── router.go
│
├── services/
│   ├── libro_service.go
│   └── libro_service_sqlite.go
│
├── test/
│
├── requests.http
├── main.go
├── go.mod
├── go.sum
└── README.md
```

---

## Justificación Técnica

### Programación Orientada a Objetos

Aunque Go no implementa orientación a objetos tradicional basada en clases y herencia, permite aplicar sus principios fundamentales mediante structs e interfaces.

**Encapsulación**

Las operaciones sobre los libros se encuentran encapsuladas dentro de los servicios, evitando el acceso directo a la base de datos desde otras capas del sistema.

**Abstracción**

La interfaz `LibroService` define el comportamiento esperado para cualquier implementación de almacenamiento de libros.

**Polimorfismo**

Gracias al uso de interfaces, es posible reemplazar SQLite por otro motor de base de datos sin modificar los handlers ni las rutas del sistema.

---

### Arquitectura por Capas

El proyecto implementa una arquitectura desacoplada compuesta por:

* Models
* Handlers
* Services
* Routers
* Database

Esta separación mejora la mantenibilidad, escalabilidad y reutilización del código.

---

### SQLite como Base de Datos

Se seleccionó SQLite debido a su simplicidad de configuración, portabilidad y bajo consumo de recursos. Al tratarse de una base de datos embebida, no requiere instalación de servidores adicionales y resulta ideal para proyectos académicos y aplicaciones ligeras.

---

### Serialización JSON

La comunicación entre cliente y servidor se realiza mediante JSON (JavaScript Object Notation), permitiendo la interoperabilidad entre distintos lenguajes y plataformas.

Ejemplo de solicitud:

```json
{
  "titulo": "Learning Go",
  "autor": "Jon Bodner",
  "isbn": "9781098139298",
  "anio_publicacion": 2021,
  "tamano_mb": 12.5,
  "disponible": true,
  "categoria_id": 1
}
```

---

## Aplicaciones Prácticas

| Ámbito        | Aplicaciones                                                                |
| ------------- | --------------------------------------------------------------------------- |
| Educación     | Gestión de bibliotecas universitarias y distribución de material académico. |
| Empresas      | Administración documental y repositorios corporativos de conocimiento.      |
| Investigación | Organización de artículos científicos y publicaciones especializadas.       |
| Gobierno      | Bibliotecas públicas digitales y conservación documental institucional.     |

---

## Autores

* David Rivadeneira

---

## Fecha

Junio 2026

