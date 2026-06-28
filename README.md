Cyber Biblio Base - Sistema de Gestión Bibliotecaria en Go

1. Información general del proyecto
    Nombre del proyecto: Cyber Biblio Base
    Lenguaje de programación: Go (Golang)
    Tipo de proyecto: API REST para gestión de información
    Fecha de desarrollo: Junio 2026

2. Datos del estudiante
    Estudiante: David Rivadeneira
    Asignatura: Programación con Go
    Institución: UIDE En Línea
    Carrera / Nivel: Programación Orientada a Objetos 1-CIB-3A

3. Objetivo del sistema
    El presente proyecto tiene como objetivo el desarrollo de una API REST en el lenguaje de programación Go, orientada a la gestión de una biblioteca digital.
    Este sistema permite aplicar los conocimientos adquiridos durante el curso, tales como estructuras de datos, programación modular, funciones, manejo de paquetes y desarrollo de servicios web.
    El sistema está diseñado para realizar operaciones fundamentales de gestión de información bibliográfica, incluyendo la creación, consulta, actualización y eliminación de registros.

4. Descripción funcional del sistema
    El sistema implementa un conjunto de funcionalidades básicas conocidas como CRUD:
      Registro de nuevos libros en el sistema.
      Consulta de todos los libros almacenados.
      Búsqueda de libros mediante identificador único.
      Actualización de la información de libros existentes.
      Eliminación de registros del sistema.
    Estas operaciones permiten simular un sistema real de gestión de información bibliotecaria.

5. Arquitectura del sistema
    El proyecto ha sido estructurado bajo un enfoque modular, con el fin de mejorar la organización, mantenibilidad y escalabilidad del código.
      5.1 Capa de modelos (models)
        Define las estructuras de datos principales del sistema, en este caso la entidad Libro, la cual representa la información bibliográfica.
      5.2 Capa de servicios (services)
        Contiene la lógica de negocio del sistema, encargada de procesar las operaciones principales sobre los datos.
      5.3 Capa de controladores (handlers)
        Gestiona las solicitudes HTTP, interpretando las peticiones del cliente y generando respuestas en formato JSON.

6. Interfaz de programación (API REST)
    El sistema expone una API REST que permite la comunicación entre el cliente y el servidor mediante el protocolo HTTP.
    Los principales endpoints implementados son:
      GET /libros → Obtiene el listado de libros registrados.
      POST /libros → Permite la creación de nuevos registros.
      PUT /libros/{id} → Actualiza la información de un libro existente.
      DELETE /libros/{id} → Elimina un registro del sistema.

7. Tecnologías utilizadas
    Lenguaje de programación Go (Golang)
    Paquete net/http para la gestión de servidores web
    encoding/json para la serialización y deserialización de datos
    Arquitectura en capas tipo MVC adaptada a Go

8. Conocimientos aplicados
    Este proyecto integra los siguientes conocimientos adquiridos durante el curso:
      Sintaxis fundamental del lenguaje Go
      Uso de funciones y modularización del código
      Implementación de estructuras de datos (structs, slices y maps)
      Principios básicos de programación orientada a objetos en Go
      Desarrollo de servicios web RESTful
      Manejo de datos en formato JSON
      Organización del código en capas

9. Mejoras futuras del sistema
    Con el objetivo de mejorar la robustez y escalabilidad del sistema, se plantean las siguientes mejoras:
    Integración con bases de datos relacionales (MySQL o PostgreSQL)
    Implementación de autenticación y autorización mediante JWT
    Documentación de la API mediante Swagger
    Incorporación de concurrencia utilizando goroutines y canales
    Despliegue en servicios en la nube

11. Conclusión
El desarrollo de este proyecto permite consolidar los conocimientos adquiridos en el curso, aplicándolos en la construcción de una API funcional en Go.
Además, se evidencia la importancia de la programación estructurada y modular para el desarrollo de sistemas escalables y mantenibles en entornos reales.
