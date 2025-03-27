package repository

import (
	"github.com/stretchr/testify/assert"
	sqlmock "github.com/zhashkevych/go-sqlxmock"
	"github.com/zhashkevych/todo-app"
	"testing"
)

func TestAuthPostgres_CreateUser(t *testing.T) {
	db, mock, err := sqlmock.Newx()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	r := NewAuthPostgres(db)

	tests := []struct {
		name    string
		mock    func()
		input   todo.User
		want    int
		wantErr bool
	}{
		{
			name: "Ok",
			mock: func() {
				rows := sqlmock.NewRows([]string{"id"}).AddRow(1)
                mock.ExpectQuery("INSERT INTO users").
                    WithArgs("Test", "test", "password_hash").WillReturnRows(rows)
			},
            input: todo.User{
                Name:         "Test",
                Username:     "test",
                PasswordHash: "password_hash",
            },
			want: 1,
		},
		{
			name: "Empty Fields",
			mock: func() {
				rows := sqlmock.NewRows([]string{"id"})
                mock.ExpectQuery("INSERT INTO users").
                    WithArgs("Test", "test", "").WillReturnRows(rows)
			},
            input: todo.User{
                Name:         "Test",
                Username:     "test",
                PasswordHash: "",
            },
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			got, err := r.CreateUser(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestAuthPostgres_GetUserByUsername(t *testing.T) {
	db, mock, err := sqlmock.Newx()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	r := NewAuthPostgres(db)

    type args struct {
        username string
    }

	tests := []struct {
		name    string
		mock    func()
		input   args
		want    todo.User
		wantErr bool
	}{
        {
            name: "Ok",
            mock: func() {
                rows := sqlmock.NewRows([]string{"id", "name", "username", "password_hash"}).
                    AddRow(1, "Test", "test", "password_hash")
                mock.ExpectQuery("SELECT (.+) FROM users").
                    WithArgs("test").WillReturnRows(rows)
            },
            input: args{"test"},
            want: todo.User{
                Id:           1,
                Name:         "Test",
                Username:     "test",
                PasswordHash: "password_hash",
            },
        },
		{
			name: "Not Found",
            mock: func() {
                rows := sqlmock.NewRows([]string{"id", "name", "username", "password_hash"})
                mock.ExpectQuery("SELECT (.+) FROM users").
                    WithArgs("not").WillReturnRows(rows)
            },
            input:   args{"not"},
            wantErr: true,
        },
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

        got, err := r.GetUserByUsername(tt.input.username)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
