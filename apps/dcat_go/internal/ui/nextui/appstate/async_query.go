package appstate

import (
	"context"
)

// Query — типобезопасный дженерик-хелпер поверх DBWorker.
// queryFn выполняется в горутине актора БД.
// onResult выполняется строго в потоке рендеринга Gio UI.
func AsyncQuery[T any](
	ctx context.Context,
	ast *AppState,
	queryFn func(ctx context.Context, ast *AppState) (T, error),
	onResult func(res T, err error),
) {
	ast.asyncWorker.RunAsync(func() func() {
		// Если контекст уже отменён, пока задача стояла в очереди, не тратим ресурсы
		if ctx.Err() != nil {
			return nil
		}

		// Выполняем запрос к БД в фоне (w.db инкапсулирован внутри актора)
		data, err := queryFn(ctx, ast)

		// Если запрос отменили во время выполнения — игнорируем результат
		if ctx.Err() != nil {
			return nil
		}

		// Возвращаем замыкание для безопасного обновления UI
		return func() {
			if onResult != nil {
				onResult(data, err)
			}
		}
	})
}
