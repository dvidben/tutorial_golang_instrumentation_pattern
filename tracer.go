package main

import (
	"context"
	"fmt"
	"time"
)

// TracingConfig holds configuration for tracing behavior
type TracingConfig struct {
	Enabled bool
}

// Global tracing configuration
var config = TracingConfig{
	Enabled: true,
}

// Tracer logs execution time
func Tracer(ctx context.Context, name string, fn func(context.Context)) {
	if !config.Enabled {
		fn(ctx)
		return
	}
	
	start := time.Now()
	fmt.Printf("[TRACE] %s: started\n", name)
	
	defer func() {
		elapsed := time.Since(start)
		fmt.Printf("[TRACE] %s: completed in %v\n", name, elapsed)
	}()
	
	fn(ctx)
}

// TracerWithReturn logs execution time and returns value
func TracerWithReturn[T any](ctx context.Context, name string, fn func(context.Context) (T, error)) (T, error) {
	var lvl int
	if val := ctx.Value("traceDepth"); val != nil {
		if level, ok := val.(int); ok {
			fmt.Printf("Extracting lvl: %d\n", level)
			lvl = level
		}
	}
	if !config.Enabled {
		return fn(ctx)
	}
	
	start := time.Now()
	fmt.Printf("[TRACE] %s: started\n", name)
	newCtx := context.WithValue(ctx, "traceDepth", lvl+1)

	defer func() {
		elapsed := time.Since(start)
		fmt.Printf("[TRACE] %s: completed in %v, level: %d\n", name, elapsed, lvl)
	}()
	
	return fn(newCtx)
}


func main() {
	ctx := context.Background()
	
	fmt.Println("=== Running with tracing ENABLED ===")
	
	// Example 1: Basic tracing
	var user string = "alice"
	var err error 
	
	Tracer(ctx, "fetch_user", func(ctx context.Context) {
		time.Sleep(100 * time.Millisecond)
		fmt.Printf("Processing user: %s\n", user)
		err = nil
	})
	
	// Example 2: Modify external variable: 

	Tracer(ctx, "fetch_user", func(ctx context.Context) {
		time.Sleep(100 * time.Millisecond)
		fmt.Printf("Processing user: %s\n", user)
		user = "charlie"
		err = nil
	})

	fmt.Printf("After fetching user, user name is %s, \n", user)

	// Example 3: Context-based tracing
	result, err := TracerWithReturn(ctx, "fetch_user_ctx", func(context.Context) (string, error) {
		time.Sleep(100 * time.Millisecond)
		return "bob", nil
	})
	fmt.Printf("Context result: %s, error: %v\n", result, err)
	
	// Disable tracing
	fmt.Println("\n=== Disabling tracing ===")
	config.Enabled = false
	
	Tracer(ctx, "fetch_user_silent", func(context.Context) {
		time.Sleep(100 * time.Millisecond)
		fmt.Printf("Processing user silently\n")
	})
	
	// Re-enable tracing
	fmt.Println("\n=== Re-enabling tracing ===")
	config.Enabled = true

	// Example 4: TracerWithReturn
	calculation, err := TracerWithReturn(ctx, "calculation", func(context.Context) (int, error) {
		time.Sleep(50 * time.Millisecond)
		return 42, nil
	})
	fmt.Printf("Calculation Result: %d\n", calculation)

	// Example 5: Nested calls:
	parentCalculation, err := TracerWithReturn(ctx, "parent", func(parentCtx context.Context) (int, error) {
		time.Sleep(50 * time.Millisecond)
		childCalculation, _ := TracerWithReturn(parentCtx, "child", func(context.Context) (int, error) {
			time.Sleep(50 * time.Millisecond)
			return 1, nil
		})
		fmt.Printf("Child Calculation Result: %d\n", childCalculation)
		return 42, nil
	})
	fmt.Printf("Calculation Result: %d\n", parentCalculation)
}
