-- +goose Up
CREATE TABLE tickets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    reservation_id uuid NOT NULL REFERENCES reservations (id),
    issued_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT tickets_reservation_id_unique UNIQUE (reservation_id)
);

-- +goose Down
DROP TABLE tickets;
