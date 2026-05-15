package service

import (
	"context"
	"testing"

	"golang-rest-api-template/pkg/models"

	"github.com/stretchr/testify/assert"
)

func TestListBooksWithTitleFilter(t *testing.T) {
	// Test that title filter is passed to the store
	want := []models.Book{{ID: 1, Title: "The Go Programming Language", Author: "Donovan"}}
	titleFilter := "go"
	store := &fakeBookStore{
		listFn: func(offset, limit int, title, author *string) ([]models.Book, error) {
			assert.Equal(t, 0, offset)
			assert.Equal(t, 10, limit)
			assert.NotNil(t, title)
			assert.Equal(t, titleFilter, *title)
			assert.Nil(t, author)
			return want, nil
		},
	}
	svc := NewBookService(store, nil)
	got, err := svc.ListBooks(context.Background(), 0, 10, &titleFilter, nil)
	assert.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestListBooksWithAuthorFilter(t *testing.T) {
	want := []models.Book{{ID: 1, Title: "The Go Programming Language", Author: "Donovan"}}
	authorFilter := "donovan"
	store := &fakeBookStore{
		listFn: func(offset, limit int, title, author *string) ([]models.Book, error) {
			assert.Equal(t, 0, offset)
			assert.Equal(t, 10, limit)
			assert.Nil(t, title)
			assert.NotNil(t, author)
			assert.Equal(t, authorFilter, *author)
			return want, nil
		},
	}
	svc := NewBookService(store, nil)
	got, err := svc.ListBooks(context.Background(), 0, 10, nil, &authorFilter)
	assert.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestListBooksWithoutTitleFilter(t *testing.T) {
	// Test that nil title filter is passed to the store
	want := []models.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan"},
		{ID: 2, Title: "Clean Code", Author: "Martin"},
	}
	store := &fakeBookStore{
		listFn: func(offset, limit int, title, author *string) ([]models.Book, error) {
			assert.Equal(t, 0, offset)
			assert.Equal(t, 10, limit)
			assert.Nil(t, title)
			assert.Nil(t, author)
			return want, nil
		},
	}
	svc := NewBookService(store, nil)
	got, err := svc.ListBooks(context.Background(), 0, 10, nil, nil)
	assert.NoError(t, err)
	assert.Equal(t, len(want), len(got))
}
