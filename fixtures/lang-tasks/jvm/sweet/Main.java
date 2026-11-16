// Java 甜点：小 OOP 层次。
interface Greeter {
  String greet(String name);
}

final class FormalGreeter implements Greeter {
  public String greet(String name) {
    return "Hello, " + name;
  }
}

public class Main {
  public static void main(String[] args) {
    Greeter g = new FormalGreeter();
    System.out.println(g.greet("legacy"));
  }
}
