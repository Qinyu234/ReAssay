import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.security.MessageDigest;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

public final class ReassayFs {

    public static final class Command {
        public final String kind;
        public final String path;
        public final String src;
        public final String dst;
        public final long from;
        public final long to;
        public final long after;
        public final byte[] content;

        public Command(String kind, String path, String src, String dst,
                       long from, long to, long after, byte[] content) {
            this.kind = kind;
            this.path = path;
            this.src = src;
            this.dst = dst;
            this.from = from;
            this.to = to;
            this.after = after;
            this.content = content;
        }
    }

    public static final class Workspace {
        final Path root;
        final Path state;

        public Workspace(String root) throws IOException {
            this.root = Paths.get(root).toRealPath().normalize();
            Files.createDirectories(this.root);
            this.state = this.root.getParent().resolve(this.root.getFileName() + ".reassay");
            Files.createDirectories(this.state);
        }

        Path resolve(String rel) throws IOException {
            if (rel == null || rel.isEmpty() || Paths.get(rel).isAbsolute()) {
                throw new IllegalArgumentException("invalid subtree path");
            }
            Path current = root;
            for (String component : rel.replace('\\', '/').split("/")) {
                if (component.equals(".") || component.equals("..") || component.isEmpty()) {
                    throw new IllegalArgumentException("invalid subtree path");
                }
                String stem = component.split("\\.")[0].toUpperCase();
                if (RESERVED.contains(stem) || component.endsWith(".") || component.endsWith(" ")) {
                    throw new IllegalArgumentException("invalid subtree path");
                }
                current = current.resolve(component);
            }
            if (!current.startsWith(root)) {
                throw new IllegalArgumentException("path escapes subtree");
            }
            return current;
        }

        static final java.util.Set<String> RESERVED = new java.util.HashSet<>();
        static {
            RESERVED.add("CON"); RESERVED.add("PRN"); RESERVED.add("AUX"); RESERVED.add("NUL");
            for (int n = 1; n <= 9; n++) { RESERVED.add("COM" + n); RESERVED.add("LPT" + n); }
        }

        public byte[] readBytes(String rel) throws IOException {
            return Files.readAllBytes(resolve(rel));
        }

        public boolean existsFile(String rel) {
            try {
                return Files.isRegularFile(resolve(rel));
            } catch (IOException e) {
                return false;
            }
        }

        public void writeBytes(String rel, byte[] content) throws IOException {
            Path target = resolve(rel);
            Files.createDirectories(target.getParent());
            Files.write(target, content);
        }

        public void remove(String rel) throws IOException {
            Files.delete(resolve(rel));
        }

        public Map<String, byte[]> snapshot() throws IOException {
            Map<String, byte[]> world = new TreeMap<>();
            try (var stream = Files.walk(root)) {
                for (Path p : (Iterable<Path>) stream::iterator) {
                    if (Files.isRegularFile(p)) {
                        String rel = root.relativize(p).toString().replace('\\', '/');
                        world.put(rel, Files.readAllBytes(p));
                    }
                }
            }
            return world;
        }

        Path objectPath(String rel) {
            return state.resolve("objects").resolve(rel.replace("/", "__").replace("\\", "__"));
        }

        void retain(String rel, byte[] content) throws IOException {
            Path target = objectPath(rel);
            Files.createDirectories(target.getParent());
            Files.write(target, content);
        }

        byte[] recall(String rel) throws IOException {
            Path target = objectPath(rel);
            return Files.exists(target) ? Files.readAllBytes(target) : null;
        }

        void release(String rel) throws IOException {
            Files.deleteIfExists(objectPath(rel));
        }

        public String read(String rel) throws IOException {
            return new String(readBytes(rel));
        }

        public void write(String rel, byte[] content) throws IOException {
            writeBytes(rel, content);
        }

        public void append(String rel, byte[] content) throws IOException {
            writeBytes(rel, concat(readBytes(rel), content));
        }

        public void edit(String rel, long from, long to, byte[] content) throws IOException {
            String prior = read(rel);
            List<String> lines = new ArrayList<>(List.of(prior.split("\n", -1)));
            if (from < 1 || from > to || to > lines.size()) {
                throw new IllegalArgumentException("edit range out of bounds");
            }
            List<String> repl = new ArrayList<>(List.of(new String(content).split("\n", -1)));
            List<String> next = new ArrayList<>();
            next.addAll(lines.subList(0, (int) (from - 1)));
            next.addAll(repl);
            next.addAll(lines.subList((int) to, lines.size()));
            writeBytes(rel, String.join("\n", next).getBytes());
        }

        public void insert(String rel, long after, byte[] content) throws IOException {
            String prior = read(rel);
            List<String> lines = new ArrayList<>(List.of(prior.split("\n", -1)));
            if (after > lines.size()) {
                throw new IllegalArgumentException("insert anchor out of bounds");
            }
            List<String> ins = new ArrayList<>(List.of(new String(content).split("\n", -1)));
            List<String> next = new ArrayList<>();
            next.addAll(lines.subList(0, (int) after));
            next.addAll(ins);
            next.addAll(lines.subList((int) after, lines.size()));
            writeBytes(rel, String.join("\n", next).getBytes());
        }

        public void deletePath(String rel) throws IOException {
            byte[] prior = readBytes(rel);
            retain(rel, prior);
            remove(rel);
        }

        public void restorePath(String rel) throws IOException {
            if (existsFile(rel)) throw new IOException("restore target already present");
            byte[] recalled = recall(rel);
            if (recalled == null) throw new IOException("no retained bytes for restore");
            writeBytes(rel, recalled);
            release(rel);
        }

        public void copyPath(String src, String dst) throws IOException {
            writeBytes(dst, readBytes(src));
        }

        public void movePath(String src, String dst) throws IOException {
            if (existsFile(dst)) throw new IOException("move destination already present");
            writeBytes(dst, readBytes(src));
            remove(src);
        }

        public List<String> listDir(String rel) throws IOException {
            List<String> out = new ArrayList<>();
            try (var stream = Files.list(resolve(rel))) {
                for (Path p : (Iterable<Path>) stream::iterator) out.add(p.getFileName().toString());
            }
            out.sort(Comparator.naturalOrder());
            return out;
        }

        public Map<String, Object> statPath(String rel) throws IOException {
            var stat = Files.readAttributes(resolve(rel), "size:isRegularFile");
            Map<String, Object> out = new TreeMap<>();
            out.put("path", rel);
            out.put("isFile", stat.get("isRegularFile"));
            out.put("size", stat.get("size"));
            return out;
        }

        public Map<String, Object> statBlob(String rel) throws Exception {
            byte[] data = readBytes(rel);
            MessageDigest digest = MessageDigest.getInstance("SHA-256");
            Map<String, Object> out = new TreeMap<>();
            out.put("path", rel);
            out.put("size", data.length);
            out.put("sha256", toHex(digest.digest(data)));
            return out;
        }
    }

    static byte[] concat(byte[] a, byte[] b) {
        byte[] out = new byte[a.length + b.length];
        System.arraycopy(a, 0, out, 0, a.length);
        System.arraycopy(b, 0, out, a.length, b.length);
        return out;
    }

    static String toHex(byte[] data) {
        StringBuilder sb = new StringBuilder();
        for (byte b : data) sb.append(String.format("%02x", b));
        return sb.toString();
    }

    public static Command inverse(Workspace ws, Command c) throws Exception {
        switch (c.kind) {
            case "write":
                if (ws.existsFile(c.path)) {
                    return new Command("write", c.path, null, null, 0, 0, 0, ws.readBytes(c.path));
                }
                return new Command("delete_path", c.path, null, null, 0, 0, 0, null);
            case "edit":
            case "insert":
            case "append":
                return new Command("write", c.path, null, null, 0, 0, 0, ws.readBytes(c.path));
            case "delete_path":
                ws.readBytes(c.path);
                return new Command("restore_path", c.path, null, null, 0, 0, 0, null);
            case "restore_path":
                return new Command("delete_path", c.path, null, null, 0, 0, 0, null);
            case "copy_path":
                if (ws.existsFile(c.dst)) {
                    return new Command("write", c.dst, null, null, 0, 0, 0, ws.readBytes(c.dst));
                }
                return new Command("delete_path", c.dst, null, null, 0, 0, 0, null);
            case "move_path":
                return new Command("move_path", null, c.dst, c.src, 0, 0, 0, null);
            default:
                throw new IllegalArgumentException("cannot invert observation");
        }
    }

    public static void apply(Workspace ws, Command c) throws Exception {
        switch (c.kind) {
            case "write": ws.write(c.path, c.content); return;
            case "append": ws.append(c.path, c.content); return;
            case "edit": ws.edit(c.path, c.from, c.to, c.content); return;
            case "insert": ws.insert(c.path, c.after, c.content); return;
            case "delete_path": ws.deletePath(c.path); return;
            case "restore_path": ws.restorePath(c.path); return;
            case "copy_path": ws.copyPath(c.src, c.dst); return;
            case "move_path": ws.movePath(c.src, c.dst); return;
            default: throw new IllegalArgumentException("cannot apply observation");
        }
    }
}
