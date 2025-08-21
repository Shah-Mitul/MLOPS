package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
)

func main() {
    const totalTickets = 100
    remainingTickets := totalTickets

    reader := bufio.NewReader(os.Stdin)

    fmt.Print("Enter your first name: ")
    firstName, _ := reader.ReadString('\n')
    firstName = strings.TrimSpace(firstName)

    fmt.Print("Enter your last name: ")
    lastName, _ := reader.ReadString('\n')
    lastName = strings.TrimSpace(lastName)

    fmt.Print("Enter your Email ID: ")
    emailID, _ := reader.ReadString('\n')
    emailID = strings.TrimSpace(emailID)

    fmt.Print("Enter number of tickets to book: ")
    ticketsInput, _ := reader.ReadString('\n')
    ticketsInput = strings.TrimSpace(ticketsInput)
    ticketsToBook, err := strconv.Atoi(ticketsInput)
    if err != nil || ticketsToBook <= 0 {
        fmt.Println("Invalid number of tickets.")
        return
    }

    if ticketsToBook > remainingTickets {
        fmt.Printf("Sorry, only %d tickets are remaining.\n", remainingTickets)
        return
    }

    remainingTickets -= ticketsToBook

    fmt.Println("\nBooking Details:")
    fmt.Println("First Name:", firstName)
    fmt.Println("Last Name:", lastName)
    fmt.Println("Email ID:", emailID)
    fmt.Println("Tickets Booked:", ticketsToBook)
    fmt.Println("Total Remaining Tickets:", remainingTickets)
}
