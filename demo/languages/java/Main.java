import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import java.util.concurrent.atomic.AtomicInteger;

record Task(String name, int cost) {}

record Summary(int tasks, int cost, int workers) {}

public class Main {
    static Summary run(List<Task> tasks) throws Exception {
        AtomicInteger total = new AtomicInteger();
        try (var executor = Executors.newVirtualThreadPerTaskExecutor()) {
            List<Future<Integer>> futures = new ArrayList<>();
            for (Task task : tasks) {
                futures.add(executor.submit(() -> {
                    Thread.sleep(task.cost());
                    return task.cost();
                }));
            }
            for (Future<Integer> future : futures) {
                total.addAndGet(future.get());
            }
        }
        return new Summary(tasks.size(), total.get(), tasks.size());
    }

    public static void main(String[] args) throws Exception {
        var summary = run(List.of(
            new Task("parse", 10),
            new Task("index", 20),
            new Task("verify", 30)
        ));
        System.out.printf("JAVA_OK tasks=%d cost=%d workers=%d%n", summary.tasks(), summary.cost(), summary.workers());
    }
}
