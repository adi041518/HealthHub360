package jobs

import (
	"HealthHub360/services"
	"fmt"

	db "github.com/KanapuramVaishnavi/Core/config/db"
	common "github.com/KanapuramVaishnavi/Core/coreServices"
	"github.com/KanapuramVaishnavi/Core/util"
	"github.com/twilio/twilio-go"
	api "github.com/twilio/twilio-go/rest/api/v2010"

	"context"
	"log"
	"time"

	"github.com/robfig/cron/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func StartDailyScheduler() {
	log.Println(" Starting Job Scheduler")

	c := cron.New(cron.WithSeconds())

	c.AddFunc("5 0 * * *", func() {
		log.Println("Running Daily Doctor Timeslot Scheduler...")
		RunTodayScheduler()
	})
	//0 */6 * * *
	// Medicine reminder – every 5 seconds
	c.AddFunc("0 */6 * * *", func() {
		log.Println(" Running Medicine Reminders (every 5 seconds)...")
		RunMedicineReminders()
	})

	c.Start()
	log.Println("Job Scheduler started")
}

func RunTodayScheduler() {
	today := time.Now()
	doctors := GetAllDoctors()

	for _, d := range doctors {
		doctor, ok := d.(map[string]interface{})
		if !ok {
			log.Println("Invalid doctor record:", d)
			continue
		}
		doctorId, ok := doctor["code"].(string)
		if !ok {
			log.Println("Invalid doctorId:", doctor)
			continue
		}

		hospitalId, ok := doctor["createdBy"].(string)
		if !ok {
			log.Println("Invalid hospitalId:", doctor)
			continue
		}
		err := CreateDailySlots(context.Background(), doctorId, hospitalId, today)

		if err != nil {
			log.Println("Error generating slots for doctor:", doctorId, err)
		}
	}
}

func GetAllDoctors() []interface{} {
	coll := db.OpenCollections("DOCTOR")
	docs, err := db.FindAll(context.Background(), coll, nil, nil)
	if err != nil {
		log.Println("Error from the findAll function:", err)
	}
	return docs
}
func GetAllPatients() []interface{} {
	coll := db.OpenCollections(util.PatientCollection)
	docs, err := db.FindAll(context.Background(), coll, nil, nil)
	if err != nil {
		log.Println("Error form the findall Function", err)
	}
	return docs
}
func CreateDailySlots(ctx context.Context, doctorId string, hospitalId string, date time.Time) error {

	weekday := date.Weekday().String()

	isWeeklyOff := (weekday == "Saturday" || weekday == "Sunday")
	isLeave, _ := IsDoctorOnLeave(doctorId, date)

	slots := []map[string]interface{}{}
	if !isWeeklyOff && !isLeave {
		slots = Generate30MinSlots("10:00", "18:00")
	}
	dateStr := date.Format("02-01-2006")
	dateModified, err := common.NormalizeDate(dateStr)
	if err != nil {
		log.Println("Error while normalizing the date in creating slots: ", err)
		return err
	}
	record := bson.M{
		"doctorId":    doctorId,
		"hospitalId":  hospitalId,
		"date":        dateModified,
		"day":         weekday,
		"isWeeklyOff": isWeeklyOff,
		"isLeave":     isLeave,
		"slots":       slots,
		"createdAt":   time.Now(),
	}

	coll := db.OpenCollections("DOCTOR_TIMESLOTS")
	_, err = db.CreateOne(ctx, coll, record)
	return err
}
func IsDoctorOnLeave(doctorId string, date time.Time) (bool, error) {
	leaveColl := db.OpenCollections("DOCTOR_LEAVES")

	filter := bson.M{
		"doctorId": doctorId,
		"date":     date.Format("02-01-2006"),
	}
	count, err := leaveColl.CountDocuments(context.Background(), filter)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
func Generate30MinSlots(start string, end string) []map[string]interface{} {
	layout := "15:04"
	startTime, _ := time.Parse(layout, start)
	endTime, _ := time.Parse(layout, end)

	slots := []map[string]interface{}{}

	for startTime.Before(endTime) {
		slotEnd := startTime.Add(30 * time.Minute)

		slots = append(slots, map[string]interface{}{
			"start":       startTime.Format(layout),
			"end":         slotEnd.Format(layout),
			"isAvailable": true,
			"isBooked":    false,
			"patientId":   "",
		})

		startTime = slotEnd
	}
	return slots
}
func SeedDoctorLeaves() {
	coll := db.OpenCollections("DOCTOR_LEAVES")

	staticLeaves := []struct {
		DoctorId string
		Date     string
	}{
		{"D0001", "23-12-2025"},
		{"D0002", "22-12-2025"},
	}

	for _, leave := range staticLeaves {

		filter := bson.M{
			"doctorId": leave.DoctorId,
			"date":     leave.Date,
		}

		count, err := coll.CountDocuments(context.Background(), filter)
		if err != nil {
			log.Println("Error checking leave:", err)
			continue
		}

		if count == 0 {
			_, err := coll.InsertOne(context.Background(), bson.M{
				"doctorId": leave.DoctorId,
				"date":     leave.Date,
			})

			if err != nil {
				log.Println("Error inserting static leave:", err)
			}
		}
	}
}
func GetMapFromCode(collection string, code string) (map[string]interface{}, error) {
	Filter := bson.M{"code": code}
	Collection := db.OpenCollections(collection)
	result := make(map[string]interface{})
	err := db.FindOne(context.Background(), Collection, Filter, result)
	if err != nil {
		return nil, err
	}
	return result, nil
}
func RunMedicineReminders() {
	patients := GetAllPatients()
	for _, p := range patients {
		pMap, ok := p.(map[string]interface{})
		if !ok {
			log.Println("p is not a map")
		}

		appid, err := services.GetLatestAppointmentIDFromPatient(pMap)
		if err != nil {
			log.Println("Error from Getting latest Appointment form the Patient", err)
		}
		appointment, err := GetMapFromCode(util.AppointmentCollection, appid)
		if err != nil {
			log.Println("Error from Fetching Appointment By Code", err)
		}
		medicalRecord, err := GetMapFromCode(util.MedicalRecordCollection, appointment["medicalId"].(string))
		if err != nil {
			log.Println("Error from Fetching the Medical Record By Code", err)
		}
		prescription, err := GetMapFromCode(util.PrescriptionCollection, medicalRecord["prescriptionId"].(string))
		if err != nil {
			log.Println("Error from Fetching the Prescription Record By Code", err)
		}
		rawMeds, ok := prescription["medicines"]
		if !ok || rawMeds == nil {
			log.Println("medicines field missing in prescription")
			continue
		}

		var medicines []interface{}

		switch v := rawMeds.(type) {
		case primitive.A:
			medicines = []interface{}(v)
		case []interface{}:
			medicines = v
		default:
			log.Printf("unsupported medicines type: %T", rawMeds)
			continue
		}
		now := time.Now()
		hour := now.Hour()
		for _, m := range medicines {

			med, ok := m.(map[string]interface{})
			if !ok {
				continue
			}
			freq, ok := med["frequency"].(map[string]interface{})
			if !ok {
				continue
			}
			morning, _ := freq["morning"].(bool)
			afternoon, _ := freq["afternoon"].(bool)
			night, _ := freq["night"].(bool)

			medicineID, _ := med["medicineId"].(string)
			instructions, _ := med["instructions"].(string)

			// ⏰ Morning reminder
			if morning && hour >= 6 && hour < 12 {
				log.Println("Morining")
				sendMedicineReminder(pMap, medicineID, instructions, "Morning")
			}

			// ⏰ Afternoon reminder
			if afternoon && hour >= 12 && hour < 18 {
				log.Println("AfterNoon")
				sendMedicineReminder(pMap, medicineID, instructions, "Afternoon")
			}

			// ⏰ Night reminder
			if night && (hour >= 18 || hour < 6) {
				log.Println("Night")
				sendMedicineReminder(pMap, medicineID, instructions, "Night")
			}
		}
	}
}

func sendMedicineReminder(
	patient map[string]interface{},
	medicineID string,
	instructions string,
	timeOfDay string,
) {
	name, _ := patient["name"].(string)
	//phone, _ := patient["phoneN"].(string)
	email, _ := patient["email"].(string)
	msg := fmt.Sprintf(
		"Reminder: %s should take %s (%s) at %s.",
		name, medicineID, instructions, timeOfDay,
	)
	subject := "MEDICINE REMINDER BY HOSPITAL"
	if err := common.SendOTPToMail(email, subject, msg); err != nil {
		log.Println("Error from mail part", err)
	}
	client := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: "AC0cb8f63a9163fd178130adbb67468285",
		Password: "6e36ca4f0a76492b381c8626ccf89d1e",
	})

	params := &api.CreateMessageParams{}
	params.SetTo("+919381134266")  // Receiver numberapi "github.com/twilio/twilio-go/rest/api/v2010"
	params.SetFrom("+17409964491") // Your Twilio number
	params.SetBody(msg)

	resp, err := client.Api.CreateMessage(params)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Message SID:", *resp.Sid)
	log.Println("Mail Sent")
}
