package main

import (
	"context"
	"errors"
	"fmt"
)

//	Application services are used to compose other services and repositories. They are responsible for
//	managing transactional guarantees in place among various models. They should not contain domain
//	logic (this belongs in the domain service

//	Application services are usually very thin. They are used only for coordination, and all the other logic
//	should be pushed down into the layers underneath the application layer. Typically, we also address
//	security concerns in this layer.

type accountKey = int

const accountCtxKey = accountKey(1)

type BookingDomainService interface {
	CreateBooking(ctx context.Context, booking Booking) error
}

//	type BookingAppService struct {
//		bookingRepo          BookingRepository
//		bookingDomainService BookingDomainService
//	}
type BookingAppService struct {
	bookingRepo          BookingRepository
	bookingDomainService BookingDomainService
	emailService         EmailSender
}

func NewBookingAppService(bookingRepo BookingRepository, bookingDomainService BookingDomainService) *BookingAppService {
	return &BookingAppService{bookingRepo: bookingRepo, bookingDomainService: bookingDomainService}
}

//func (b *BookingAppService) CreateBooking(ctx context.Context, booking Booking) error {
//	u, ok := ctx.Value(accountCtxKey).(*chapter2.Customer)
//	if !ok {
//		return errors.New("invalid customer")
//	}
//
//	if u.UserID() != booking.userID.String() {
//		return errors.New("cannot create booking for other users")
//	}
//
//	if err := b.bookingDomainService.CreateBooking(ctx, booking); err != nil {
//		return fmt.Errorf("could not create booking: %w", err)
//	}
//
//	if err := b.bookingRepo.SaveBooking(ctx, booking); err != nil {
//		return fmt.Errorf("could not save booking: %w", err)
//	}
//
//	return nil
//}

func (b *BookingAppService) CreateBooking(ctx context.Context, booking Booking) error {
	u, ok := ctx.Value(accountCtxKey).(*Customer)
	if !ok {
		return errors.New("invalid customer")
	}

	if u.UserID() != booking.userID.String() {
		return errors.New("cannot create booking for other users")
	}

	if err := b.bookingDomainService.CreateBooking(ctx, booking); err != nil {
		return fmt.Errorf("could not create booking: %w", err)
	}

	if err := b.bookingRepo.SaveBooking(ctx, booking); err != nil {
		return fmt.Errorf("could not save booking: %w", err)
	}

	err := b.emailService.SendEmail(ctx, ...)
	if err != nil {
		// handle it
	}

	return nil
}

//	As you can see, we do some basic authorization checks and then compose our domain layer with our
//	repository layer. In this specific instance, it would have been fine for our domain service to do the
//	persistence too (since we do not cross any domain boundaries). By the end of this code block, we will
//	have created and saved a new booking.
//	One other use case for application services is to power a user interface (UI). UIs may need to compose
//	many different domain services.
