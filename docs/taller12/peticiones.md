# Pruebas de las seis peticiones (Taller 12)

| # | Petición | Con qué credencial | Antes (taller 11) | Con las defensas | Con el usuario de la API (reto) |
| :--- | :--- | :--- | :---: | :---: | :---: |
| 1 | GET /alquileres | Ninguna | 401 | 401 | 401 |
| 2 | POST /login con operario | Ninguna | 200 | 200 | 200 |
| 3 | GET /alquileres | Token de operario | 200 | 200 | 200 |
| 4 | PATCH /alquileres/1/estado a `Reservado` | Token de cliente | 403 | 403 | 403 |
| 5 | PATCH /alquileres/1/estado a `Reservado` | Token de operario | 200 | 200 | 200 |
| 6 | PATCH /alquileres/1/estado a `Finalizado`, estando en `Reservado` | Token de operario | 422 | 422 | 422 |