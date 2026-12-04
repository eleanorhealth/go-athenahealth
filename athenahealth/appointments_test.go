package athenahealth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestHTTPClient_GetAppointment(t *testing.T) {
	assert := assert.New(t)

	h := func(w http.ResponseWriter, r *http.Request) {
		b, _ := os.ReadFile("./resources/GetAppointment.json")
		_, _ = w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	appointment, err := athenaClient.GetAppointment(context.Background(), "1")

	assert.NotNil(appointment)
	assert.NoError(err)
}

func TestHTTPClient_ListAppointmentCustomFields(t *testing.T) {
	assert := assert.New(t)

	h := func(w http.ResponseWriter, r *http.Request) {
		b, _ := os.ReadFile("./resources/ListAppointmentCustomFields.json")
		_, _ = w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	customFields, err := athenaClient.ListAppointmentCustomFields(context.Background())

	assert.Len(customFields, 2)
	assert.NoError(err)
}

func TestHTTPClient_ListBookedAppointments(t *testing.T) {
	assert := assert.New(t)

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal("1", r.URL.Query().Get("providerid"))
		assert.Equal("06/01/2020", r.URL.Query().Get("startdate"))
		assert.Equal("06/03/2020", r.URL.Query().Get("enddate"))
		assert.Equal(AppointmentStatusCancelled.String(), r.URL.Query().Get("appointmentstatus"))

		b, _ := os.ReadFile("./resources/ListBookedAppointments.json")
		_, _ = w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	opts := &ListBookedAppointmentsOptions{
		ProviderID:        "1",
		StartDate:         time.Date(2020, 6, 1, 0, 0, 0, 0, time.UTC),
		EndDate:           time.Date(2020, 6, 3, 0, 0, 0, 0, time.UTC),
		AppointmentStatus: func() *AppointmentStatus { a := AppointmentStatusCancelled; return &a }(),
	}

	res, err := athenaClient.ListBookedAppointments(context.Background(), opts)

	assert.Len(res.BookedAppointments, 2)
	assert.Equal(res.Pagination.NextOffset, 30)
	assert.Equal(res.Pagination.PreviousOffset, 10)
	assert.Equal(res.Pagination.TotalCount, 2)
	assert.NoError(err)
}

func TestHTTPClient_ListBookedAppointments_DecimalCopay(t *testing.T) {
	assert := assert.New(t)

	h := func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"totalcount": 2, "appointments": [
			{"appointmentid": "1", "copay": 17.86, "appointmentcopay": {"collectedforother": 0, "collectedforappointment": 5.5, "insurancecopay": 17.86}},
			{"appointmentid": "2", "copay": "25.00", "appointmentcopay": {"collectedforother": "0", "collectedforappointment": "0", "insurancecopay": "25.00"}}
		]}`))
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	res, err := athenaClient.ListBookedAppointments(context.Background(), nil)

	assert.NoError(err)
	assert.Len(res.BookedAppointments, 2)
	assert.Equal(NumberString("17.86"), res.BookedAppointments[0].Copay)
	assert.Equal(NumberString("5.5"), res.BookedAppointments[0].AppointmentCopay.CollectedForAppointment)
	assert.Equal(NumberString("25.00"), res.BookedAppointments[1].Copay)
	assert.Equal(NumberString("25.00"), res.BookedAppointments[1].AppointmentCopay.InsuranceCopay)
}

func TestHTTPClient_ListChangedAppointments(t *testing.T) {
	assert := assert.New(t)

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal("1", r.URL.Query().Get("providerid"))
		assert.Equal("06/01/2020 15:30:45", r.URL.Query().Get("showprocessedstartdatetime"))
		assert.Equal("06/02/2020 12:30:45", r.URL.Query().Get("showprocessedenddatetime"))

		b, _ := os.ReadFile("./resources/ListChangedAppointments.json")
		_, _ = w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	opts := &ListChangedAppointmentsOptions{
		ProviderID:                 "1",
		ShowProcessedStartDatetime: time.Date(2020, 6, 1, 15, 30, 45, 0, time.UTC),
		ShowProcessedEndDatetime:   time.Date(2020, 6, 2, 12, 30, 45, 0, time.UTC),
	}

	appointments, err := athenaClient.ListChangedAppointments(context.Background(), opts)

	assert.Len(appointments, 2)
	assert.NoError(err)
}

func TestHTTPClient_CreateAppointmentNote(t *testing.T) {
	assert := assert.New(t)

	called := false
	h := func(w http.ResponseWriter, r *http.Request) {
		reqBody, _ := io.ReadAll(r.Body)
		defer func() { _ = r.Body.Close() }()

		assert.Contains(string(reqBody), "notetext=test+note")

		called = true
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	opts := &CreateAppointmentNoteOptions{
		AppointmentID: "1",
		NoteText:      "test note",
	}

	err := athenaClient.CreateAppointmentNote(context.Background(), "1", opts)

	assert.NoError(err)
	assert.True(called)
}

func TestHTTPClient_ListAppointmentNotes(t *testing.T) {
	assert := assert.New(t)

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal("1", r.URL.Query().Get("appointmentid"))

		b, _ := os.ReadFile("./resources/ListAppointmentNotes.json")
		_, _ = w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	opts := &ListAppointmentNotesOptions{
		AppointmentID: "1",
	}

	appointments, err := athenaClient.ListAppointmentNotes(context.Background(), "1", opts)

	assert.Len(appointments, 2)
	assert.NoError(err)
}

func TestHTTPClient_UpdateAppointmentNote(t *testing.T) {
	assert := assert.New(t)

	called := false
	h := func(w http.ResponseWriter, r *http.Request) {
		reqBody, _ := io.ReadAll(r.Body)
		defer func() { _ = r.Body.Close() }()

		assert.Contains(string(reqBody), "notetext=test+note")
		assert.Contains(string(reqBody), "noteid=2")

		called = true
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	opts := &UpdateAppointmentNoteOptions{
		AppointmentID: "1",
		NoteID:        "2",
		NoteText:      "test note",
	}

	err := athenaClient.UpdateAppointmentNote(context.Background(), "1", "2", opts)

	assert.NoError(err)
	assert.True(called)
}

func TestHTTPClient_DeleteAppointmentNote(t *testing.T) {
	assert := assert.New(t)

	called := false
	h := func(w http.ResponseWriter, r *http.Request) {
		reqBody, _ := io.ReadAll(r.Body)
		defer func() { _ = r.Body.Close() }()

		assert.Contains(string(reqBody), "noteid=1")

		called = true
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	opts := &DeleteAppointmentNoteOptions{
		AppointmentID: "1",
		NoteID:        "1",
	}

	err := athenaClient.DeleteAppointmentNote(context.Background(), "1", "1", opts)

	assert.NoError(err)
	assert.True(called)
}

func TestHTTPClient_ListOpenAppointmentSlots(t *testing.T) {
	assert := assert.New(t)

	deptID := 1

	endDate := time.Now()
	startDate := time.Now()

	opts := &ListOpenAppointmentSlotOptions{
		AppointmentTypeID:           1,
		ReasonIDs:                   []int{2, 3},
		BypassScheduleTimeChecks:    true,
		EndDate:                     endDate,
		ProviderIDs:                 []int{4, 5},
		StartDate:                   startDate,
		IgnoreSchedulablePermission: true,
		ShowFrozenSlots:             true,
		Limit:                       6,
		Offset:                      7,
	}

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(strconv.Itoa(deptID), r.URL.Query().Get("departmentid"))
		assert.Equal("1", r.URL.Query().Get("appointmenttypeid"))
		assert.Equal("2,3", r.URL.Query().Get("reasonid"))
		assert.Equal("true", r.URL.Query().Get("bypassscheduletimechecks"))
		assert.Equal(endDate.Format("01/02/2006"), r.URL.Query().Get("enddate"))
		assert.Equal("4,5", r.URL.Query().Get("providerid"))
		assert.Equal(startDate.Format("01/02/2006"), r.URL.Query().Get("startdate"))
		assert.Equal("true", r.URL.Query().Get("ignoreschedulablepermission"))
		assert.Equal("true", r.URL.Query().Get("showfrozenslots"))
		assert.Equal("6", r.URL.Query().Get("limit"))
		assert.Equal("7", r.URL.Query().Get("offset"))

		b, _ := os.ReadFile("./resources/ListOpenAppointmentSlots.json")
		_, _ = w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	slotsRes, err := athenaClient.ListOpenAppointmentSlots(context.Background(), deptID, opts)

	assert.Len(slotsRes.Appointments, 237)
	assert.NoError(err)
}

func TestHTTPClient_BookAppointment(t *testing.T) {
	assert := assert.New(t)

	patientID := "1"
	apptID := "2"

	opts := &BookAppointmentOptions{
		AppointmentTypeID:           3,
		BookingNote:                 "Hello World!",
		DepartmentID:                4,
		DoNotSendConfirmationEmail:  true,
		IgnoreSchedulablePermission: true,
		NoPatientCase:               true,
		ReasonID:                    5,
		Urgent:                      true,
	}

	h := func(w http.ResponseWriter, r *http.Request) {
		reqBody, _ := io.ReadAll(r.Body)
		defer func() { _ = r.Body.Close() }()

		assert.Contains(string(reqBody), "appointmenttypeid=3")
		assert.Contains(string(reqBody), "bookingnote=Hello+World%21")
		assert.Contains(string(reqBody), "departmentid=4")
		assert.Contains(string(reqBody), "donotsendconfirmationemail=true")
		assert.Contains(string(reqBody), "ignoreschedulablepermission=true")
		assert.Contains(string(reqBody), "nopatientcase=true")
		assert.Contains(string(reqBody), "reasonid=5")
		assert.Contains(string(reqBody), "urgent=true")

		b, _ := os.ReadFile("./resources/BookAppointment.json")
		_, _ = w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	_, err := athenaClient.BookAppointment(context.Background(), patientID, apptID, opts)

	assert.NoError(err)
}

func TestHTTPClient_UpdateBookedAppointment_IntResponse(t *testing.T) {
	assert := assert.New(t)

	apptID := "1230322"

	opts := &UpdateBookedAppointmentOptions{
		AppointmentTypeID:     func() *string { a := "opts.AppointmentTypeID"; return &a }(),
		DepartmentID:          func() *string { a := "opts.DepartmentID"; return &a }(),
		ProviderID:            func() *string { a := "opts.ProviderID"; return &a }(),
		SupervisingProviderID: func() *string { a := "opts.SupervisingProviderID"; return &a }(),
	}

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.NoError(r.ParseForm())

		assert.Equal(r.Form.Get("appointmenttypeid"), *opts.AppointmentTypeID)
		assert.Equal(r.Form.Get("departmentid"), *opts.DepartmentID)
		assert.Equal(r.Form.Get("providerid"), *opts.ProviderID)
		assert.Equal(r.Form.Get("supervisingproviderid"), *opts.SupervisingProviderID)

		assert.Equal(r.URL.Path, fmt.Sprintf("/appointments/booked/%s", apptID))

		b, _ := os.ReadFile("./resources/UpdateBookedAppointment_IntResponse.json")
		_, _ = w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	updateErr := athenaClient.UpdateBookedAppointment(context.Background(), apptID, opts)
	assert.NoError(updateErr)
}

func TestHTTPClient_UpdateBookedAppointment_StringResponse(t *testing.T) {
	assert := assert.New(t)

	apptID := "1230322"

	opts := &UpdateBookedAppointmentOptions{
		AppointmentTypeID:     func() *string { a := "opts.AppointmentTypeID"; return &a }(),
		DepartmentID:          func() *string { a := "opts.DepartmentID"; return &a }(),
		ProviderID:            func() *string { a := "opts.ProviderID"; return &a }(),
		SupervisingProviderID: func() *string { a := "opts.SupervisingProviderID"; return &a }(),
	}

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.NoError(r.ParseForm())

		assert.Equal(r.Form.Get("appointmenttypeid"), *opts.AppointmentTypeID)
		assert.Equal(r.Form.Get("departmentid"), *opts.DepartmentID)
		assert.Equal(r.Form.Get("providerid"), *opts.ProviderID)
		assert.Equal(r.Form.Get("supervisingproviderid"), *opts.SupervisingProviderID)

		assert.Equal(r.URL.Path, fmt.Sprintf("/appointments/booked/%s", apptID))

		b, _ := os.ReadFile("./resources/UpdateBookedAppointment_StringResponse.json")
		_, _ = w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	updateErr := athenaClient.UpdateBookedAppointment(context.Background(), apptID, opts)
	assert.Error(updateErr)
	assert.Equal(updateErr.Error(), "Invalid PROVIDERID input")
}

func TestHTTPClient_RescheduleAppointment(t *testing.T) {
	assert := assert.New(t)

	opts := &RescheduleAppointmentOptions{
		AppointmentCancelReasonID:   func() *int { a := 2; return &a }(),
		IgnoreSchedulablePermission: func() *bool { a := true; return &a }(),
		NewAppointmentID:            123,
		NoPatientCase:               func() *bool { a := false; return &a }(),
		PatientID:                   456,
		ReasonID:                    func() *int { a := 3; return &a }(),
		RescheduleReason:            func() *string { a := "Other commitments"; return &a }(),
	}

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.NoError(r.ParseForm())

		assert.Equal(r.Form.Get("appointmentcancelreasonid"), strconv.Itoa(*opts.AppointmentCancelReasonID))
		assert.Equal(r.Form.Get("ignoreschedulablepermission"), strconv.FormatBool(*opts.IgnoreSchedulablePermission))
		assert.Equal(r.Form.Get("newappointmentid"), strconv.Itoa(opts.NewAppointmentID))
		assert.Equal(r.Form.Get("nopatientcase"), strconv.FormatBool(*opts.NoPatientCase))
		assert.Equal(r.Form.Get("patientid"), strconv.Itoa(opts.PatientID))
		assert.Equal(r.Form.Get("reasonid"), strconv.Itoa(*opts.ReasonID))
		assert.Equal(r.Form.Get("reschedulereason"), *opts.RescheduleReason)
		assert.Equal(r.URL.Path, fmt.Sprintf("/appointments/%d/reschedule", 998877))

		b, _ := os.ReadFile("./resources/RescheduleAppointment.json")
		_, _ = w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	rescheduleAppointmentResult, err := athenaClient.RescheduleAppointment(context.Background(), 998877, opts)
	assert.NotNil(rescheduleAppointmentResult)
	assert.NoError(err)
	assert.Equal("25.00", rescheduleAppointmentResult.AppointmentCopay)
	assert.Equal("APT12345", rescheduleAppointmentResult.AppointmentID)
	assert.Equal(AppointmentStatusFuture, rescheduleAppointmentResult.AppointmentStatus)
	assert.Equal("Checkup", rescheduleAppointmentResult.AppointmentType)
	assert.Equal("ATT12345", rescheduleAppointmentResult.AppointmentTypeID)
	assert.Len(rescheduleAppointmentResult.Claims, 1)
	assert.Equal("25.00", rescheduleAppointmentResult.Copay)
	assert.Equal("06/20/2023", rescheduleAppointmentResult.Date)
	assert.Equal("DPT12345", rescheduleAppointmentResult.DepartmentID)
	assert.Equal(30, rescheduleAppointmentResult.Duration)
	assert.Equal("true", rescheduleAppointmentResult.FrozenYN)
	assert.Equal(764012, rescheduleAppointmentResult.HL7ProviderID)
	assert.Equal("John Doe", rescheduleAppointmentResult.Patient)
	assert.Equal("Checkup", rescheduleAppointmentResult.PatientAppointmentTypeName)
	assert.Equal("P12345", rescheduleAppointmentResult.PatientID)
	assert.Equal("PR12345", rescheduleAppointmentResult.ProviderID)
	assert.Equal("RFP12345", rescheduleAppointmentResult.ReferringProviderID)
	assert.Equal("RNP12345", rescheduleAppointmentResult.RenderingProviderID)
	assert.Equal("APT98765", rescheduleAppointmentResult.RescheduledAppointmentID)
	assert.Equal("15:00", rescheduleAppointmentResult.StartCheckIn)
	assert.Equal("15:30", rescheduleAppointmentResult.StartTime)
	assert.Equal("15:10", rescheduleAppointmentResult.StopCheckIn)
	assert.Equal("SPP12345", rescheduleAppointmentResult.SupervisingProviderID)
	assert.Equal("true", rescheduleAppointmentResult.UrgentYN)
	assert.Len(rescheduleAppointmentResult.UseExpectedProcedureCodes, 1)
	assert.Equal("V12345", rescheduleAppointmentResult.VisitID)
}

func TestHTTPClient_FreezeAppointmentSlot(t *testing.T) {
	assert := assert.New(t)

	type testCase struct {
		Msg      string
		Freeze   bool
		Resource string
		Error    error
	}

	cases := []testCase{
		{
			Msg:      "Freeze appointment slot",
			Freeze:   true,
			Resource: "./resources/FreezeAppointmentSlotOk.json",
			Error:    nil,
		},
		{
			Msg:      "Unfreeze appointment slot",
			Freeze:   false,
			Resource: "./resources/FreezeAppointmentSlotOk.json",
			Error:    nil,
		},
		{
			Msg:      "Freeze appointment slot error other",
			Freeze:   true,
			Resource: "./resources/FreezeAppointmentSlotError.json",
			Error:    errors.New("oops"),
		},
		{
			Msg:      "freeze appointment slot error ErrAppointmentSlotAlreadyFrozen",
			Freeze:   false,
			Resource: "./resources/FreezeAppointmentSlotErrorFrozen.json",
			Error:    ErrAppointmentSlotAlreadyFrozen,
		},
	}

	apptID, opts := "1230322", &FreezeOrUnfreezeAppointmentSlotOptions{
		RequiresCancellation: true,
	}

	for _, testCase := range cases {
		h := func(w http.ResponseWriter, r *http.Request) {
			assert.NoError(r.ParseForm())

			assert.Equal(r.Form.Get("requirescancellation"), strconv.FormatBool(opts.RequiresCancellation))
			assert.Equal(r.Form.Get("freeze"), strconv.FormatBool(testCase.Freeze), testCase.Msg)

			assert.Equal(r.URL.Path, fmt.Sprintf("/appointments/%s/freeze", apptID))

			b, _ := os.ReadFile(testCase.Resource)
			_, _ = w.Write(b)
		}

		athenaClient, ts := testClient(h)
		defer ts.Close()

		var err error

		if testCase.Freeze {
			err = athenaClient.FreezeAppointmentSlot(context.Background(), apptID, opts)
		} else {
			err = athenaClient.UnfreezeAppointmentSlot(context.Background(), apptID, opts)
		}

		if testCase.Error != nil {
			assert.ErrorContains(err, testCase.Error.Error(), testCase.Msg)
		} else {
			assert.NoError(err, testCase.Msg)
		}
	}
}

func TestHTTPClient_CancelAppointment(t *testing.T) {
	assert := assert.New(t)

	opts := &CancelAppointmentOptions{
		PatientID:                   "456",
		AppointmentCancelReasonID:   func() *string { a := "2"; return &a }(),
		CancellationReason:          func() *string { a := "LA transition"; return &a }(),
		IgnoreSchedulablePermission: func() *bool { a := true; return &a }(),
		NoPatientCase:               func() *bool { a := false; return &a }(),
	}

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.NoError(r.ParseForm())

		assert.Equal(http.MethodPut, r.Method)
		assert.Equal("/appointments/123/cancel", r.URL.Path)
		assert.Equal("456", r.Form.Get("patientid"))
		assert.Equal("2", r.Form.Get("appointmentcancelreasonid"))
		assert.Equal("LA transition", r.Form.Get("cancellationreason"))
		assert.Equal("true", r.Form.Get("ignoreschedulablepermission"))
		assert.Equal("false", r.Form.Get("nopatientcase"))

		_, _ = w.Write([]byte(`{}`))
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	assert.NoError(athenaClient.CancelAppointment(context.Background(), "123", opts))
}

func TestHTTPClient_CancelAppointment_ErrorMessage(t *testing.T) {
	assert := assert.New(t)

	h := func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"errormessage":"The appointment is already cancelled."}`))
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	err := athenaClient.CancelAppointment(context.Background(), "123", &CancelAppointmentOptions{PatientID: "456"})
	assert.EqualError(err, "The appointment is already cancelled.")
}

func TestHTTPClient_CancelAppointment_MissingParams(t *testing.T) {
	assert := assert.New(t)

	athenaClient, ts := testClient(nil)
	defer ts.Close()

	assert.Error(athenaClient.CancelAppointment(context.Background(), "", &CancelAppointmentOptions{PatientID: "456"}))
	assert.Error(athenaClient.CancelAppointment(context.Background(), "123", nil))
	assert.Error(athenaClient.CancelAppointment(context.Background(), "123", &CancelAppointmentOptions{}))
}
