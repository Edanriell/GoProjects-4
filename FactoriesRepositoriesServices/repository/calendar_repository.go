package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v4"
)

//	Repositories are the parts of our code that contain the logic necessary to access data sources. A data
//	source can be a wide variety of things, such as a file on disk, a spreadsheet, or an AWS S3 bucket, but
//	in most projects, it is a database.

//	By using a repository layer, you can centralize common data access code and make your system
//	more maintainable by decoupling from a specific database technology. For example, your company
//	may have a desire to move from one cloud provider to another, and the database options are slightly
//	different; perhaps one has a MySQL offering, and the other offers only the NoSQL databases. In this
//	instance, we know we only need to rearchitect a small portion of our system (the repository layer) to
//	be able to enable this change.

type BookingRepository interface {
	SaveBooking(ctx context.Context, booking Booking) error
	DeleteBooking(ctx context.Context, booking Booking) error
}

type PostgresRepository struct {
	connPool *pgx.Conn
}

func NewPostgresRepository(ctx context.Context, dbConnString string) (*PostgresRepository, error) {
	conn, err := pgx.Connect(ctx, dbConnString)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to db: %w", err)
	}
	defer conn.Close(ctx)

	return &PostgresRepository{connPool: conn}, nil
}

func (p PostgresRepository) SaveBooking(ctx context.Context, booking Booking) error {
	_, err := p.connPool.Exec(
		ctx,
		"INSERT into bookings (id, from, to, hair_dresser_id) VALUES ($1,$2,$3,$4)",
		booking.id.String(),
		booking.from.String(),
		booking.to.String(),
		booking.hairDresserID.String(),
	)
	if err != nil {
		return fmt.Errorf("failed to SaveBooking: %w", err)
	}
	return nil
}

func (p PostgresRepository) DeleteBooking(ctx context.Context, booking Booking) error {
	_, err := p.connPool.Exec(
		ctx,
		"DELETE from bookings WHERE id = $1",
		booking.id,
	)
	if err != nil {
		return fmt.Errorf("failed to DeleteBooking: %w", err)
	}
	return nil
}
