# Quick comparison: Go vs Python vs JavaScript

| Concept | Go | Python | JavaScript (ES6+) |
| --- | ---: | ---: | ---: |
| Variable declaration | `var x int = 5` / `x := 5` | `x = 5` | `let x = 5` / `const x = 5` |
| Function (single-line) | `func add(a, b int) int { return a + b }` | `def add(a, b): return a + b` | `const add = (a, b) => a + b` |
| Method / receiver | `type Person struct{ Name string }` + `func (p Person) Greet() string` | `class Person: def __init__(...); def greet(self): ...` | `class Person { constructor(name){} greet(){} }` |
| If / else | `if x > 0 { ... } else { ... }` | `if x > 0: ... else: ...` | `if (x > 0) { ... } else { ... }` |
| Loop (for) | `for i := 0; i < 5; i++ {}` / `for i, v := range arr {}` | `for i in range(5):` / `for v in arr:` | `for (let i=0;i<5;i++) {}` / `for (const v of arr) {}` |
| While | `for cond { ... }` (Go uses `for` as `while`) | `while cond:` | `while (cond) { ... }` |
| Concurrency | goroutines + channels (`go f()` / `chan`) | `threading` / `asyncio` | `async/await`, Web Workers |
| Typing | Static, compiled | Dynamic, interpreted | Dynamic, typically JIT'd |
| Tooling & formatting | `go fmt`, `go test`, `go vet` | `pytest`, `black`, `flake8` | `node`, `npm/yarn`, `eslint`, `prettier` |

---

## Full examples

Each example shows the same concept in all three languages. Copy any section to try it locally.

### Variable declaration

Go

    var x int = 5
    x := 5 // short declaration with type inference

Python

    x = 5  # dynamic typing

JavaScript

    let x = 5
    // or
    const x = 5

### Functions

Go

    func add(a, b int) int {
        return a + b
    }

Python

    def add(a, b):
        return a + b

JavaScript

    const add = (a, b) => a + b

### Methods / receivers

Go

    type Person struct {
        Name string
    }

    func (p Person) Greet() string {
        return "Hi " + p.Name
    }

Python

    class Person:
        def __init__(self, name):
            self.name = name

        def greet(self):
            return 'Hi ' + self.name

JavaScript

    class Person {
        constructor(name) { this.name = name }
        greet() { return 'Hi ' + this.name }
    }

### If / else

Go

    if x > 0 {
        fmt.Println("pos")
    } else {
        fmt.Println("non-pos")
    }

Python

    if x > 0:
        print('pos')
    else:
        print('non-pos')

JavaScript

    if (x > 0) {
        console.log('pos')
    } else {
        console.log('non-pos')
    }

### Loops

Go

    for i := 0; i < 5; i++ {
        fmt.Println(i)
    }
    // or iterate with range
    for i, v := range arr {
        // ...
    }

Python

    for i in range(5):
        print(i)

    for v in arr:
        # ...
        pass

JavaScript

    for (let i = 0; i < 5; i++) console.log(i);
    for (const v of arr) { console.log(v) }

### While / single-loop form

Go (uses `for` as `while`)

    for cond {
        // ...
    }

Python

    while cond:
        # ...
        pass

JavaScript

    while (cond) {
        // ...
    }

### Error handling

Go

    func divide(a, b float64) (float64, error) {
        if b == 0 {
            return 0, fmt.Errorf("divide by zero")
        }
        return a / b, nil
    }

    result, err := divide(10, 0)
    if err != nil {
        fmt.Println("error:", err)
    } else {
        fmt.Println(result)
    }

Python

    def divide(a, b):
        if b == 0:
            raise ValueError('divide by zero')
        return a / b

    try:
        result = divide(10, 0)
    except ValueError as e:
        print('error:', e)

JavaScript

    function divide(a, b) {
        if (b === 0) throw new Error('divide by zero');
        return a / b;
    }

    try {
        const result = divide(10, 0);
        console.log(result);
    } catch (e) {
        console.log('error:', e.message);
    }

### Interfaces

Go

    type Greeter interface {
        Greet() string
    }

    type Person struct{ Name string }

    func (p Person) Greet() string { return "Hi " + p.Name }

    func greet(g Greeter) { fmt.Println(g.Greet()) }

    greet(Person{Name: "Alice"})

Python (duck-typing)

    class Person:
        def __init__(self, name):
            self.name = name

        def greet(self):
            return 'Hi ' + self.name

    def greet(obj):
        print(obj.greet())

    greet(Person('Alice'))

JavaScript (duck-typing)

    const person = { name: 'Alice', greet() { return 'Hi ' + this.name } };
    function greet(g) { console.log(g.greet()); }
    greet(person);

### Slices and Arrays

Go

    // fixed-size array
    var a [3]int = [3]int{1, 2, 3}

    // slice (dynamic view)
    s := []int{1, 2, 3}
    s = append(s, 4)
    fmt.Println(a) // [1 2 3]
    fmt.Println(s) // [1 2 3 4]

    // slice a range of an array
    r := a[:2] // slice referencing first two elements

Python

    # tuple is fixed-length, list is dynamic
    t = (1, 2, 3)
    l = [1, 2, 3]
    l.append(4)
    print(t)  # (1, 2, 3)
    print(l)  # [1, 2, 3, 4]

    # slicing
    r = l[0:2]

JavaScript

    // arrays are dynamic
    const a = [1, 2, 3];
    a.push(4);
    console.log(a); // [1, 2, 3, 4]

    // slice returns a shallow copy
    const r = a.slice(0, 2);

### Notes

- Go is statically typed and compiled; Python and JavaScript are dynamic and usually interpreted/JIT'd.
- Go emphasizes simple tooling and formatting (`go fmt`) and has built-in concurrency primitives (goroutines, channels).

### Concurrency

Go

    // worker pool using goroutines + channels
    func worker(id int, jobs <-chan int, results chan<- int) {
        for j := range jobs {
            fmt.Println("worker", id, "processing job", j)
            results <- j * 2
        }
    }

    func main() {
        jobs := make(chan int, 5)
        results := make(chan int, 5)
        for w := 1; w <= 3; w++ {
            go worker(w, jobs, results)
        }
        for j := 1; j <= 5; j++ {
            jobs <- j
        }
        close(jobs)
        for a := 1; a <= 5; a++ {
            fmt.Println(<-results)
        }
    }

Python

    # threading + Queue (useful for I/O-bound work; CPU-bound work is limited by the GIL)
    import threading, queue

    def worker(q):
        while True:
            item = q.get()
            if item is None:
                break
            print('processing', item)
            q.task_done()

    q = queue.Queue()
    threads = []
    for i in range(3):
        t = threading.Thread(target=worker, args=(q,))
        t.start()
        threads.append(t)

    for item in range(5):
        q.put(item)
    q.join()
    for _ in threads:
        q.put(None)
    for t in threads:
        t.join()

    # asyncio example (preferred for high-concurrency async I/O)
    import asyncio

    async def do_work(n):
        print('start', n)
        await asyncio.sleep(1)
        print('done', n)
        return n * 2

    async def main_async():
        results = await asyncio.gather(*(do_work(i) for i in range(5)))
        print(results)

    # asyncio.run(main_async())

JavaScript (ES6+)

    // async/await + Promise.all runs many async tasks concurrently (on the event loop)
    async function doWork(n) {
      console.log('start', n);
      await new Promise(r => setTimeout(r, 1000));
      console.log('done', n);
      return n * 2;
    }

    async function main() {
      const results = await Promise.all([0,1,2,3,4].map(doWork));
      console.log(results);
    }

    main();

Short comparison

- Go: lightweight goroutines and channels for communicating state; great for concurrent servers and pipelines.
- Python: real threading exists but the GIL limits CPU-bound parallelism; use `multiprocessing` for CPU work or `asyncio` for scalable I/O concurrency.
- JavaScript: single-threaded event loop with async/await and Promises for non-blocking I/O; use Web Workers / Worker Threads for parallelism when needed.

Buffered channels & equivalents

The earlier Go example used buffered channels created like:

    jobs := make(chan int, 5)
    results := make(chan int, 5)

What that means:

- The `5` sets the channel buffer capacity. Sending to the channel will not block until the buffer is full.
- When the buffer is full, the sender blocks until a receiver reads from the channel. This provides simple backpressure.

Go (explicit)

    // create buffered channels so the sender can enqueue up to 5 jobs without blocking
    jobs := make(chan int, 5)
    results := make(chan int, 5)

    go func() {
        for j := 1; j <= 10; j++ {
            jobs <- j // will block once 5 items are queued until workers consume
            fmt.Println("enqueued", j)
        }
        close(jobs)
    }()

    // workers and result collection as in the previous example

Python (Queue with maxsize)

    import queue, threading

    q = queue.Queue(maxsize=5)  # maxsize=5 provides the same bounded-buffer behavior

    def producer(q):
        for i in range(10):
            q.put(i)  # will block when the queue has 5 items until a consumer gets one
            print('enqueued', i)
        q.join()

    # consumers read from q similarly to the Go workers

JavaScript (concurrency limiter)

    // JavaScript has no built-in buffered channel; for async tasks you limit concurrency.
    // Simple semaphore-like limiter:

    function limiter(concurrency) {
      let running = 0;
      const queue = [];
      const next = () => {
        if (running >= concurrency || queue.length === 0) return;
        running++;
        const {fn, resolve} = queue.shift();
        fn().then(res => { resolve(res); running--; next(); });
      };
      return fn => new Promise(res => { queue.push({fn, resolve: res}); next(); });
    }

    const limit5 = limiter(5);
    // use limit5(() => doWork(n)) to ensure at most 5 concurrent doWork calls

When to use which pattern

- Use buffered channels in Go for simple producer/consumer pipelines with natural backpressure.
- Use `queue.Queue(maxsize=...)` in Python for the same effect when working with threads or processes.
- In JavaScript, limit the number of concurrent Promises (semaphores / worker pools) since the event loop is single-threaded but I/O is non-blocking.
