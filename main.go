package main

import (
	"os"
)

func main() {
	_, err := os.Create("out/newfile.txt")
	if err != nil {
		panic(err)
	}

	// ctx := context.Background()

	// conn, err := simple_connection.CheckConnection(ctx)
	// if err != nil {
	// 	panic(err)
	// }

	// if err := simple_sql.CreateTable(ctx, conn); err != nil {
	// 	panic(err)
	// }

	// newTask := simple_sql.TaskModel{
	// 	Title:       "Покормить собаку",
	// 	Description: "Насыпать 50 грамм корма",
	// 	Completed:   false,
	// 	CreatedAt:   time.Now(),
	// }

	// if err := simple_sql.InsertRow(ctx, conn, newTask); err != nil {
	// 	panic(err)
	// }

	// tasks, err := simple_sql.SelectRows(ctx, conn)
	// if err != nil {
	// 	panic(err)
	// }

	// for _, task := range tasks {
	// 	if task.ID == 1 {
	// 		task.Title = "Убраться в комнате"
	// 		task.Description = "Пока мама не пришла"
	// 		task.Completed = true
	// 		now := time.Now()
	// 		task.CompletedAt = &now

	// 		if err := simple_sql.UpdateRow(ctx, conn, task); err != nil {
	// 			panic(err)
	// 		}
	// 		break
	// 	}
	// }

	// pp.Println(tasks)
	// fmt.Println("succeed!")
}
