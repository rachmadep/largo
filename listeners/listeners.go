package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(HandleExample),
	laravel.Listen(RecordActivity),
	laravel.Listen(InvalidateCacheOnActivity),
	laravel.Listen(InvalidateCacheOnWorkspaceSync),
	laravel.Listen(LogLoginThrottled),
	laravel.Listen(LogPasswordReset),
	laravel.Listen(LogEmailVerified),
	laravel.Listen(LogWorkflowFailed),
	laravel.Listen(DispatchProjectWebhooks),
}
