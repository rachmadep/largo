package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&SendReminders{},
	&TasksList{},
	&TasksCreate{},
	&RecurringRun{},
}
