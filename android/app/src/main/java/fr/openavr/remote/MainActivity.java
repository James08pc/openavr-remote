package fr.openavr.remote;

import android.app.Activity;
import android.content.SharedPreferences;
import android.graphics.Color;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.view.HapticFeedbackConstants;
import android.view.KeyEvent;
import android.view.Window;
import android.webkit.JavascriptInterface;
import android.webkit.WebSettings;
import android.webkit.WebView;

import org.json.JSONObject;

import java.io.BufferedReader;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.Inet4Address;
import java.net.InetAddress;
import java.net.InetSocketAddress;
import java.net.InterfaceAddress;
import java.net.NetworkInterface;
import java.net.Socket;
import java.nio.charset.Charset;
import java.util.ArrayList;
import java.util.Collections;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Set;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicBoolean;

/**
 * OpenAVR Remote : télécommande réseau pour amplis Pioneer (protocole texte, port TCP 8102 ou 23).
 * L'interface est en HTML (web/index.html, copié dans les assets) ; cette classe gère le réseau.
 */
public class MainActivity extends Activity {

    private static final Charset ASCII = Charset.forName("US-ASCII");

    private WebView web;
    private final Handler ui = new Handler(Looper.getMainLooper());
    private final ExecutorService writer = Executors.newSingleThreadExecutor();
    private final AtomicBoolean discovering = new AtomicBoolean(false);
    private volatile Socket socket;
    private volatile OutputStream out;
    private volatile int generation = 0;
    private SharedPreferences prefs;

    @Override
    protected void onCreate(Bundle b) {
        super.onCreate(b);
        Window w = getWindow();
        w.setStatusBarColor(Color.parseColor("#08090C"));
        w.setNavigationBarColor(Color.parseColor("#08090C"));
        prefs = getSharedPreferences("remote", MODE_PRIVATE);

        web = new WebView(this);
        web.setBackgroundColor(Color.parseColor("#08090C"));
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        web.addJavascriptInterface(new Bridge(), "Amp");
        web.loadUrl("file:///android_asset/index.html");
        setContentView(web);
    }

    /** Les touches volume du téléphone règlent le volume de l'ampli. */
    @Override
    public boolean dispatchKeyEvent(KeyEvent e) {
        int k = e.getKeyCode();
        if ((k == KeyEvent.KEYCODE_VOLUME_UP || k == KeyEvent.KEYCODE_VOLUME_DOWN)
                && prefs.getBoolean("hwvol", true) && out != null) {
            if (e.getAction() == KeyEvent.ACTION_DOWN) {
                send(k == KeyEvent.KEYCODE_VOLUME_UP ? "VU" : "VD");
            }
            return true;
        }
        return super.dispatchKeyEvent(e);
    }

    @Override
    protected void onResume() {
        super.onResume();
        js("onAppResume()");
    }

    @Override
    protected void onDestroy() {
        disconnect();
        writer.shutdownNow();
        super.onDestroy();
    }

    private void js(final String code) {
        ui.post(new Runnable() {
            public void run() {
                if (web != null) web.evaluateJavascript("try{" + code + "}catch(e){}", null);
            }
        });
    }

    private void event(String type, String data) {
        js("onAmp(" + JSONObject.quote(type) + "," + JSONObject.quote(data == null ? "" : data) + ")");
    }

    /* ---------------- Connexion ---------------- */

    private void connect(final String host, final int port) {
        disconnect();
        final int gen = ++generation;
        event("status", "connecting");
        new Thread(new Runnable() {
            public void run() {
                Socket s = new Socket();
                try {
                    s.connect(new InetSocketAddress(host, port), 4000);
                    s.setKeepAlive(true);
                    s.setTcpNoDelay(true);
                    if (gen != generation) { s.close(); return; }
                    socket = s;
                    out = s.getOutputStream();
                    event("status", "connected");
                    BufferedReader in = new BufferedReader(new InputStreamReader(s.getInputStream(), ASCII));
                    StringBuilder line = new StringBuilder();
                    int c;
                    while ((c = in.read()) != -1) {
                        if (c == '\r' || c == '\n') {
                            if (line.length() > 0) { event("line", line.toString()); line.setLength(0); }
                        } else {
                            line.append((char) c);
                        }
                    }
                } catch (Exception ex) {
                    if (gen == generation) event("error", String.valueOf(ex.getMessage()));
                } finally {
                    try { s.close(); } catch (Exception ignored) {}
                    if (gen == generation) {
                        socket = null; out = null;
                        event("status", "disconnected");
                    }
                }
            }
        }, "amp-reader").start();
    }

    private void disconnect() {
        generation++;
        Socket s = socket;
        socket = null; out = null;
        if (s != null) try { s.close(); } catch (Exception ignored) {}
    }

    private void send(final String cmd) {
        writer.execute(new Runnable() {
            public void run() {
                OutputStream o = out;
                if (o == null) return;
                try {
                    o.write((cmd + "\r").getBytes(ASCII));
                    o.flush();
                } catch (Exception ex) {
                    event("error", String.valueOf(ex.getMessage()));
                    disconnect();
                    event("status", "disconnected");
                }
            }
        });
    }

    /* ---------------- Recherche automatique de l'ampli ---------------- */

    /** Adresses du réseau local (/24) du téléphone, ex. "192.168.1.". */
    private static List<String> localPrefixes() {
        Set<String> out = new LinkedHashSet<>();
        try {
            for (NetworkInterface ni : Collections.list(NetworkInterface.getNetworkInterfaces())) {
                if (!ni.isUp() || ni.isLoopback()) continue;
                for (InterfaceAddress ia : ni.getInterfaceAddresses()) {
                    InetAddress a = ia.getAddress();
                    if (a instanceof Inet4Address && a.isSiteLocalAddress()) {
                        byte[] b = a.getAddress();
                        out.add((b[0] & 255) + "." + (b[1] & 255) + "." + (b[2] & 255) + ".");
                    }
                }
            }
        } catch (Exception ignored) {}
        return new ArrayList<>(out);
    }

    /** Vérifie qu'une adresse répond comme un ampli Pioneer ; renvoie le modèle, "" si inconnu, null sinon. */
    private static String probe(String ip, int port) {
        Socket s = new Socket();
        try {
            s.connect(new InetSocketAddress(ip, port), 450);
            s.setSoTimeout(400);
            OutputStream o = s.getOutputStream();
            o.write("\r?RGD\r?P\r".getBytes(ASCII));
            o.flush();
            InputStream in = s.getInputStream();
            StringBuilder all = new StringBuilder();
            long end = System.currentTimeMillis() + 1600;
            byte[] buf = new byte[512];
            boolean pioneer = false;
            while (System.currentTimeMillis() < end) {
                int n;
                try { n = in.read(buf); } catch (java.net.SocketTimeoutException t) { continue; }
                if (n < 0) break;
                all.append(new String(buf, 0, n, ASCII));
                String txt = all.toString();
                int i = txt.indexOf("RGD");
                if (i >= 0 && txt.indexOf('\n', i) > 0) {
                    String l = txt.substring(i, txt.indexOf('\n', i)).trim();
                    int lt = l.lastIndexOf('<'), gt = l.lastIndexOf('>');
                    String model = (lt >= 0 && gt > lt) ? l.substring(lt + 1, gt) : l.substring(3);
                    int slash = model.indexOf('/');
                    return (slash > 0 ? model.substring(0, slash) : model).trim();
                }
                if (txt.contains("PWR0") || txt.contains("PWR1")) pioneer = true;
            }
            return pioneer ? "" : null;
        } catch (Exception e) {
            return null;
        } finally {
            try { s.close(); } catch (Exception ignored) {}
        }
    }

    private void discover(final int port) {
        if (!discovering.compareAndSet(false, true)) return;
        new Thread(new Runnable() {
            public void run() {
                try {
                    List<String> prefixes = localPrefixes();
                    if (prefixes.isEmpty()) { event("discover", "nonetwork"); return; }
                    ExecutorService pool = Executors.newFixedThreadPool(48);
                    for (final String p : prefixes) {
                        for (int i = 1; i < 255; i++) {
                            final String ip = p + i;
                            pool.execute(new Runnable() {
                                public void run() {
                                    String model = probe(ip, port);
                                    if (model != null) event("found", ip + "|" + model);
                                }
                            });
                        }
                    }
                    pool.shutdown();
                    pool.awaitTermination(30, TimeUnit.SECONDS);
                    event("discover", "done");
                } catch (Exception e) {
                    event("discover", "done");
                } finally {
                    discovering.set(false);
                }
            }
        }, "amp-discover").start();
    }

    private class Bridge {
        @JavascriptInterface public void connect(String host, int port) { MainActivity.this.connect(host, port); }
        @JavascriptInterface public void disconnect() { MainActivity.this.disconnect(); event("status", "disconnected"); }
        @JavascriptInterface public void send(String cmd) { MainActivity.this.send(cmd); }
        @JavascriptInterface public boolean isConnected() { return out != null; }
        @JavascriptInterface public void discover(int port) { MainActivity.this.discover(port); }
        @JavascriptInterface public void setHardwareVolume(boolean on) { prefs.edit().putBoolean("hwvol", on).apply(); }
        @JavascriptInterface public void vibrate(int ms) {
            ui.post(new Runnable() { public void run() {
                if (web != null) web.performHapticFeedback(HapticFeedbackConstants.KEYBOARD_TAP, HapticFeedbackConstants.FLAG_IGNORE_GLOBAL_SETTING);
            }});
        }
    }
}
