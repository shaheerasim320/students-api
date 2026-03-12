package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/shaheerasim320/students-api/internal/storage"
	"github.com/shaheerasim320/students-api/internal/types"
	"github.com/shaheerasim320/students-api/internal/utils/response"
)

func New(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("creating a student")
		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)

		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.Error(fmt.Errorf("empty body")))
			return
		}

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.Error(err))
			return
		}

		// request validation
		if err := validator.New().Struct(student); err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(err.(validator.ValidationErrors)))
			return
		}

		newStudent, err := storage.CreateStudent(
			student.Name,
			student.Email,
			student.Age,
		)

		slog.Info("user created successfully", slog.String("userId", fmt.Sprint(newStudent.Id)))

		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}

		response.WriteJson(w, http.StatusCreated, newStudent)
	}
}

func GetById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		slog.Info("Getting student", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64)

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.Error(err))
			return
		}

		student, err := storage.GetStudentById(intId)
		if err != nil {
			slog.Error("error getting user", slog.String("id", id))
			response.WriteJson(w, http.StatusInternalServerError, response.Error(err))
			return
		}

		response.WriteJson(w, http.StatusOK, student)
	}
}

func GetList(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("getting all students")

		students, err := storage.GetStudents()
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
		}

		response.WriteJson(w, http.StatusOK, students)
	}
}

func Update(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		slog.Info("Updating student", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.Error(err))
			return
		}

		var student types.Student
		err = json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(err,io.EOF){
			response.WriteJson(w,http.StatusBadRequest,response.Error(fmt.Errorf("empty body")))
			return 
		}

		if err!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.Error(err))
			return
		}

		if err:=validator.New().Struct(student);err!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.ValidationError(err.(validator.ValidationErrors)))
			return 
		}

		updatedStudent,err:=storage.UpdateStudent(intId,student.Name,student.Email,student.Age)
		if err!=nil{
			slog.Error("error updating student",slog.String("id",id),slog.String("error",err.Error()))
			response.WriteJson(w,http.StatusInternalServerError,response.Error(err))
			return 
		}

		response.WriteJson(w,http.StatusOK,updatedStudent)
	}
}

func Patch(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id:=r.PathValue("id")
		slog.Info("patching student", slog.String("id", id))

		intId,err:=strconv.ParseInt(id,10,64)
		if err!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.Error(err))
			return
		}

		var updates types.UpdateStudent
		err=json.NewDecoder(r.Body).Decode(&updates)

		if errors.Is(err,io.EOF){
			response.WriteJson(w,http.StatusBadRequest,response.Error(fmt.Errorf("empty body")))
			return
		}

		if err!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.Error(err))
			return
		}

		if err:=validator.New().Struct(updates);err!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.ValidationError(err.(validator.ValidationErrors)))
			return
		}

		updatedStudent,err:=storage.PatchStudent(intId,updates.Name,updates.Email,updates.Age)
		if err!=nil{
			slog.Error("patch failed", slog.String("id", id), slog.Any("error", err))
			response.WriteJson(w,http.StatusInternalServerError,response.Error(err))
			return 
		}

		response.WriteJson(w,http.StatusOK,updatedStudent)
	}
}

func Delete(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id:=r.PathValue("id")
		slog.Info("delet student",slog.String("id",id))

		intId,err:=strconv.ParseInt(id,10,64)
		if err!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.Error(err))
			return 
		}

		err=storage.DeleteStudent(intId)
		if err!=nil{
			slog.Error("Failed to delete student",slog.String("id",id),slog.Any("error",err))
			response.WriteJson(w,http.StatusInternalServerError,response.Error(err))
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
