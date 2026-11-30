package reassay.shim;

import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.net.Socket;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.atomic.AtomicLong;

/** ReAssay Java zero-dependency stdlib shim (local Windows & Linux). */
public final class ReassayShim {
    private static final AtomicLong NEXT_REQ_ID = new AtomicLong(1);

    private ReassayShim() {}

    private static String reqEnv(String key) {
        String val = System.getenv(key);
        if (val == null || val.trim().isEmpty()) {
            throw new IllegalStateException("Missing required environment variable: " + key);
        }
        return val.trim();
    }

    private static String jsonEscape(String s) {
        StringBuilder sb = new StringBuilder(s.length() + 2);
        sb.append('"');
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            switch (c) {
                case '"': sb.append("\\\""); break;
                case '\\': sb.append("\\\\"); break;
                case '\n': sb.append("\\n"); break;
                case '\r': sb.append("\\r"); break;
                case '\t': sb.append("\\t"); break;
                default:
                    if (c < 0x20) {
                        sb.append(String.format("\\u%04x", (int) c));
                    } else {
                        sb.append(c);
                    }
            }
        }
        sb.append('"');
        return sb.toString();
    }

    private static String extractJsonStringAfter(String haystack, String marker) {
        int idx = haystack.indexOf(marker);
        if (idx < 0) return "";
        String rest = haystack.substring(idx + marker.length()).trim();
        if (!rest.startsWith("\"")) return "";
        StringBuilder out = new StringBuilder();
        for (int i = 1; i < rest.length(); i++) {
            char c = rest.charAt(i);
            if (c == '"') return out.toString();
            if (c == '\\' && i + 1 < rest.length()) {
                char n = rest.charAt(++i);
                switch (n) {
                    case '"': out.append('"'); break;
                    case '\\': out.append('\\'); break;
                    case '/': out.append('/'); break;
                    case 'n': out.append('\n'); break;
                    case 'r': out.append('\r'); break;
                    case 't': out.append('\t'); break;
                    case 'u':
                        if (i + 4 < rest.length()) {
                            int code = Integer.parseInt(rest.substring(i + 1, i + 5), 16);
                            out.append((char) code);
                            i += 4;
                        }
                        break;
                    default: out.append(n);
                }
            } else {
                out.append(c);
            }
        }
        return out.toString();
    }

    private static String callTool(String name, String argsJsonObj) throws IOException {
        String addr = reqEnv("REASSAY_BRIDGE_ADDR");
        String token = reqEnv("REASSAY_BRIDGE_TOKEN");
        int sep = addr.lastIndexOf(':');
        String host = addr.substring(0, sep);
        int port = Integer.parseInt(addr.substring(sep + 1));

        long id = NEXT_REQ_ID.getAndIncrement();
        String payload = "{\"jsonrpc\":\"2.0\",\"id\":" + id
                + ",\"method\":\"tools/call\",\"params\":{\"name\":" + jsonEscape(name)
                + ",\"token\":" + jsonEscape(token)
                + ",\"arguments\":" + argsJsonObj + "}}\n";

        try (Socket sock = new Socket()) {
            sock.connect(new InetSocketAddress(host, port), 30_000);
            sock.setSoTimeout(30_000);
            OutputStream os = sock.getOutputStream();
            os.write(payload.getBytes(StandardCharsets.UTF_8));
            os.flush();
            BufferedReader reader = new BufferedReader(new InputStreamReader(sock.getInputStream(), StandardCharsets.UTF_8));
            String line = reader.readLine();
            if (line == null || line.isEmpty()) {
                throw new IOException("Empty bridge response for '" + name + "'");
            }
            if (line.contains("\"error\":{")) {
                throw new IOException(extractJsonStringAfter(line, "\"message\":"));
            }
            String text = extractJsonStringAfter(line, "\"text\":");
            if (line.contains("\"isError\":true") || line.contains("\"isError\": true")) {
                throw new IOException(text.isEmpty() ? "Execution failed in '" + name + "'" : text);
            }
            return text;
        }
    }

    private static String snap() {
        return jsonEscape(reqEnv("REASSAY_BASE_SNAP_ID"));
    }

    public static String cat(String path) throws IOException {
        return callTool("cat", "{\"path\":" + jsonEscape(path) + ",\"base_snap_id\":" + snap() + "}");
    }

    public static String catRange(String path, int startLine, int endLine) throws IOException {
        return callTool("cat", "{\"path\":" + jsonEscape(path)
                + ",\"start_line\":" + startLine
                + ",\"end_line\":" + endLine
                + ",\"base_snap_id\":" + snap() + "}");
    }

    public static String ls(String dirPath) throws IOException {
        return callTool("ls", "{\"dir_path\":" + jsonEscape(dirPath) + ",\"base_snap_id\":" + snap() + "}");
    }

    public static String grep(String dirPath, String pattern, int limit) throws IOException {
        return callTool("grep", "{\"dir_path\":" + jsonEscape(dirPath)
                + ",\"pattern\":" + jsonEscape(pattern)
                + ",\"limit\":" + limit
                + ",\"base_snap_id\":" + snap() + "}");
    }

    public static String diff(String snapA, String snapB) throws IOException {
        return callTool("diff", "{\"snap_a\":" + jsonEscape(snapA) + ",\"snap_b\":" + jsonEscape(snapB) + "}");
    }

    public static String sed(String path, int startLine, int endLine, String newText) throws IOException {
        return callTool("sed", "{\"path\":" + jsonEscape(path)
                + ",\"start_line\":" + startLine
                + ",\"end_line\":" + endLine
                + ",\"new_text\":" + jsonEscape(newText)
                + ",\"base_snap_id\":" + snap() + "}");
    }

    public static String rm(String path) throws IOException {
        return callTool("rm", "{\"path\":" + jsonEscape(path) + ",\"base_snap_id\":" + snap() + "}");
    }

    public static String rmRestore(String path, String preSha256) throws IOException {
        return callTool("rm_restore", "{\"path\":" + jsonEscape(path)
                + ",\"pre_sha256\":" + jsonEscape(preSha256)
                + ",\"base_snap_id\":" + snap() + "}");
    }

    public static String mv(String src, String dst) throws IOException {
        return callTool("mv", "{\"src\":" + jsonEscape(src)
                + ",\"dst\":" + jsonEscape(dst)
                + ",\"base_snap_id\":" + snap() + "}");
    }

    public static String mkdir(String dirPath) throws IOException {
        return callTool("mkdir", "{\"dir_path\":" + jsonEscape(dirPath) + ",\"base_snap_id\":" + snap() + "}");
    }

    public static String rmdir(String dirPath) throws IOException {
        return callTool("rmdir", "{\"dir_path\":" + jsonEscape(dirPath) + ",\"base_snap_id\":" + snap() + "}");
    }

    public static String curl(String url, boolean headOnly) throws IOException {
        String method = headOnly ? "HEAD" : "GET";
        return callTool("curl", "{\"url\":" + jsonEscape(url) + ",\"method\":\"" + method + "\"}");
    }

    public static String bash(String script) throws IOException {
        return callTool("bash", "{\"script\":" + jsonEscape(script) + ",\"base_snap_id\":" + snap() + "}");
    }

    public static void execBlocked(String... ignored) {
        throw new UnsupportedOperationException(
                "Raw OS process spawn is forbidden in Run Plane. Rewrite using ReassayShim.{bash, cat, ls, grep, sed, mv, rm, mkdir, rmdir, curl}.");
    }
}
