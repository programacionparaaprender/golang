# Products API (Go + SQL Server)

API REST para administrar productos, basada en el controlador C# de ejemplo. Usa `net/http` y `database/sql` con el driver `github.com/microsoft/go-mssqldb`.

## Requisitos

- Go 1.22 o posterior.
- SQL Server accesible desde el equipo donde se ejecuta la API.

### descargar go
>- https://go.dev/dl/

### descargar dependencias externas
>- go get github.com/grsmv/goweek

### levantar proyecto
>- go run .
>- go run main.go
>- go run *.go

## Base de datos

Ejecuta [schema.sql](./schema.sql) en SQL Server Management Studio o Azure Data Studio. El script crea `ProductDB` si no existe y agrega la tabla `dbo.Products`.

La tabla tiene estas columnas: `Id`, `Name`, `Description`, `Price` y `Stock`.

## Configuración y ejecución en PowerShell

Edita el archivo `.env` en la raíz del proyecto y configura la cadena de conexión:

```dotenv
SQLSERVER_CONNECTION_STRING=Server=localhost;Database=ProductDB;User ID=sa;Password=TU_CONTRASEÑA;Encrypt=True;TrustServerCertificate=True;
```

Luego ejecuta la API desde esa carpeta:

```powershell
go run .
```

El programa carga `.env` al iniciar; las variables que ya estén definidas en el entorno tienen prioridad. `.env` está excluido de Git para evitar publicar credenciales. El puerto HTTP predeterminado es `8080`; puedes cambiarlo con la variable `PORT`.

## Endpoints

| Método | Ruta | Respuesta |
| --- | --- | --- |
| `GET` | `/api/products` | Lista de productos |
| `GET` | `/api/products/{id}` | Producto o `404` |
| `POST` | `/api/products` | Crea un producto y responde `201` |
| `PUT` | `/api/products/{id}` | Actualiza un producto y responde `204` |
| `DELETE` | `/api/products/{id}` | Elimina un producto y responde `204` |
| `GET` | `/health` | Verificación simple de la API |

El cuerpo para crear y actualizar productos es:

```json
{
  "name": "Teclado",
  "description": "Teclado mecánico",
  "price": 49.99,
  "stock": 10
}
```

Los errores se devuelven como JSON, por ejemplo `{"error":"Name is required"}`. Los identificadores inválidos devuelven `400`; los productos inexistentes devuelven `404`.
