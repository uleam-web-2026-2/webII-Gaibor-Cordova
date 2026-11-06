-- name: BuscarAlquiler :one
SELECT id, usuario_id, evento_id, estado, fecha_inicio, fecha_fin, total 
FROM alquilers 
WHERE id = $1 AND deleted_at IS NULL;

-- name: GuardarAlquiler :execrows
UPDATE alquilers 
SET usuario_id = $2, evento_id = $3, estado = $4, fecha_inicio = $5, fecha_fin = $6, total = $7 
WHERE id = $1;

