package models 

type Game struct {
    ID int
    Title string
    Developer string
    Year int
    Genre string
    Platform string
    Completed bool
}

type Sessions struct{
    GameId int
    Hours float64
    Date string
}

type Achievement struct{
    GameId int
    Name string
    unlocked bool
}