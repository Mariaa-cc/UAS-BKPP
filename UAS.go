package main

import "fmt"

type Aircraft struct {
	FlightCode   string
	Airline      string
	Passengers   int
	Fuel         float64
	Emergency    bool
	VIP          bool
	Priority     int
	PriorityName string
	Status       string
	Runway       string
}

func priorityOf(emergency, vip bool, fuel float64) (int, string) {
	if emergency || vip {
		return 1, "TERTINGGI"
	}
	if fuel < 6000 {
		return 2, "TINGGI"
	}
	if fuel <= 15000 {
		return 3, "SEDANG"
	}
	return 4, "NORMAL"
}

func main() {
	var aircraftList []Aircraft
	runwayA := "Available"
	runwayB := "Available"

	for {
		fmt.Println("\n===== AIRPORT LANDING MANAGEMENT SYSTEM =====")
		fmt.Println("1. Register Aircraft")
		fmt.Println("2. Aircraft List")
		fmt.Println("3. Landing Queue")
		fmt.Println("4. Landing Authorization")
		fmt.Println("5. Complete Landing")
		fmt.Println("6. Landing Report")
		fmt.Println("7. Exit")

		var pilihan int
		fmt.Print("Pilih Menu: ")
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			var a Aircraft
			fmt.Print("Masukkan Kode Pesawat: ")
			fmt.Scan(&a.FlightCode)
			fmt.Print("Masukkan Maskapai: ")
			fmt.Scan(&a.Airline)
			fmt.Print("Masukkan Jumlah Penumpang: ")
			fmt.Scan(&a.Passengers)
			fmt.Print("Masukkan Sisa Bahan Bakar: ")
			fmt.Scan(&a.Fuel)
			fmt.Print("Masukkan Status Darurat (true/false): ")
			fmt.Scan(&a.Emergency)
			fmt.Print("Masukkan Status VIP (true/false): ")
			fmt.Scan(&a.VIP)

			a.Priority, a.PriorityName = priorityOf(a.Emergency, a.VIP, a.Fuel)
			a.Status = "WAITING"
			if a.Emergency || a.VIP || a.Fuel < 6000 || a.Passengers >= 289 {
				a.Runway = "A"
			} else {
				a.Runway = "B"
			}
			aircraftList = append(aircraftList, a)
			fmt.Println("Aircraft Registered Successfully!")

		case 2:
			fmt.Println("\n===== AIRCRAFT LIST =====")
			if len(aircraftList) == 0 {
				fmt.Println("No Aircraft Data")
				continue
			}
			for i, a := range aircraftList {
				fmt.Printf("%d. %s - %s - Prioritas: %s - Status: %s - Runway: %s\n",
					i+1, a.FlightCode, a.Airline, a.PriorityName, a.Status, a.Runway)
			}

		case 3:
			fmt.Println("\n===== LANDING QUEUE =====")
			found := false
			for i, a := range aircraftList {
				if a.Status == "WAITING" {
					fmt.Printf("%d. %s - %s - %s (Prioritas %d)\n", i+1, a.FlightCode, a.Airline, a.PriorityName, a.Priority)
					found = true
				}
			}
			if !found {
				fmt.Println("No Aircraft Waiting")
			}

		case 4:
			index := -1
			bestPriority := 999
			for i, a := range aircraftList {
				if a.Status == "WAITING" && a.Priority < bestPriority {
					bestPriority = a.Priority
					index = i
				}
			}
			if index == -1 {
				fmt.Println("No Aircraft Waiting")
				continue
			}

			if runwayA == "Available" {
				runwayA = "Occupied"
				aircraftList[index].Runway = "A"
				aircraftList[index].Status = "APPROVED"
			} else if runwayB == "Available" {
				runwayB = "Occupied"
				aircraftList[index].Runway = "B"
				aircraftList[index].Status = "APPROVED"
			} else {
				fmt.Println("All Runways Occupied")
				continue
			}
			fmt.Println("Landing Authorized for", aircraftList[index].FlightCode)

		case 5:
			var flightCode string
			fmt.Print("Input Flight Code: ")
			fmt.Scan(&flightCode)
			found := false
			for i, a := range aircraftList {
				if a.FlightCode == flightCode {
					found = true
					if a.Status != "APPROVED" {
						fmt.Println("Aircraft is not approved for landing")
						break
					}
					aircraftList[i].Status = "LANDED"
					if aircraftList[i].Runway == "A" {
						runwayA = "Available"
					} else {
						runwayB = "Available"
					}
					fmt.Println("Landing Completed")
					break
				}
			}
			if !found {
				fmt.Println("Aircraft Not Found")
			}

		case 6:
			fmt.Println("\n===== LANDING REPORT =====")
			if len(aircraftList) == 0 {
				fmt.Println("No Aircraft Data")
				continue
			}
			for i, a := range aircraftList {
				fmt.Printf("%d. %s | %s | %s | Runway %s\n", i+1, a.FlightCode, a.PriorityName, a.Status, a.Runway)
			}

		case 7:
			fmt.Println("Exit")
			return

		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
