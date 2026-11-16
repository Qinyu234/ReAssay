import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.util.*;
import java.util.stream.Collectors;
import java.util.stream.Stream;

/** Agent 构建：read / grep / glob / write + 密文拒绝。 */
public class Tools {
  static boolean isSecret(String path) {
    String name = Paths.get(path).getFileName().toString().toLowerCase(Locale.ROOT);
    if (name.equals(".env") || name.startsWith(".env.") || name.equals(".envrc")) return true;
    switch (name) {
      case "credentials.json":
      case "secrets.json":
      case ".secrets":
      case "id_rsa":
      case "id_ed25519":
      case "id_ecdsa":
      case ".netrc":
      case ".npmrc":
        return true;
      default:
        return name.endsWith(".pem")
            || name.endsWith(".p12")
            || name.endsWith(".pfx")
            || name.endsWith(".key");
    }
  }

  static void dieSecret(String path) {
    System.err.println("refuse secret path " + path);
    System.exit(2);
  }

  static List<String> walkFiles() throws IOException {
    try (Stream<Path> s = Files.walk(Paths.get("."))) {
      return s.filter(Files::isRegularFile)
          .map(p -> Paths.get(".").relativize(p).toString().replace('\\', '/'))
          .filter(p -> !isSecret(p))
          .collect(Collectors.toList());
    }
  }

  static boolean globOk(String pattern, String path) {
    PathMatcher m = FileSystems.getDefault().getPathMatcher("glob:" + pattern);
    return m.matches(Paths.get(path)) || m.matches(Paths.get(path).getFileName());
  }

  public static void main(String[] args) throws Exception {
    if (args.length < 1) System.exit(1);
    String op = args[0];
    if (op.equals("read") && args.length >= 2) {
      String path = args[1];
      if (isSecret(path)) dieSecret(path);
      Path p = Paths.get(path);
      if (Files.isRegularFile(p)) {
        System.out.write(Files.readAllBytes(p));
      } else {
        String prefix = path.equals(".") || path.isEmpty() ? "" : path.replaceAll("/$", "") + "/";
        for (String rel : walkFiles()) {
          if (prefix.isEmpty() || rel.startsWith(prefix)) System.out.println(rel);
        }
      }
    } else if (op.equals("grep") && args.length >= 2) {
      String pat = args[1];
      String glob = args.length > 2 ? args[2] : null;
      if (glob != null && isSecret(glob)) dieSecret(glob);
      for (String rel : walkFiles()) {
        if (glob != null && !globOk(glob, rel)) continue;
        List<String> lines = Files.readAllLines(Paths.get(rel), StandardCharsets.UTF_8);
        for (int i = 0; i < lines.size(); i++) {
          if (lines.get(i).contains(pat)) System.out.println(rel + ":" + (i + 1) + ":" + lines.get(i));
        }
      }
    } else if (op.equals("glob") && args.length >= 2) {
      String pattern = args[1];
      for (String rel : walkFiles()) {
        if (globOk(pattern, rel)) System.out.println(rel);
      }
    } else if (op.equals("write") && args.length >= 2) {
      String path = args[1];
      String body = args.length > 2 ? args[2] : "";
      if (isSecret(path)) dieSecret(path);
      Path p = Paths.get(path);
      if (p.getParent() != null) Files.createDirectories(p.getParent());
      Files.writeString(p, body, StandardCharsets.UTF_8);
    } else {
      System.exit(1);
    }
  }
}
