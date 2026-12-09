package org.devcheck;

import android.app.Activity;
import android.app.ActivityManager;
import android.content.Intent;
import android.content.IntentFilter;
import android.os.Build;
import android.os.Bundle;
import android.os.StatFs;
import android.os.BatteryManager;
import android.media.MediaCodecList;
import android.media.MediaCodecInfo;
import android.media.MediaDrm;
import android.util.DisplayMetrics;
import android.widget.*;
import android.view.View;
import org.json.*;
import java.io.*;
import java.util.UUID;

public class MainActivity extends Activity {
    private TextView output;
    private String report = "";
    private Button save;
    private interface Probe { String get() throws Exception; }
    private JSONObject check(String name, String source, Probe probe) throws JSONException {
        JSONObject row = new JSONObject(); row.put("name", name); row.put("source", source);
        try { row.put("output", probe.get()); row.put("status", "ok"); }
        catch (Exception e) { row.put("status", "unavailable"); row.put("error", e.toString()); }
        return row;
    }
    @Override public void onCreate(Bundle b) {
        super.onCreate(b);
        LinearLayout root = new LinearLayout(this); root.setOrientation(1); root.setPadding(24,24,24,24);
        Button collect = new Button(this); collect.setText("Диагностика / Diagnose");
        save = new Button(this); save.setText("Сохранить JSON / Save JSON"); save.setEnabled(false);
        output = new TextView(this); output.setText("devcheck — Android / TV"); output.setTextIsSelectable(true);
        ScrollView scroll = new ScrollView(this); scroll.addView(output);
        root.addView(collect); root.addView(save); root.addView(scroll,new LinearLayout.LayoutParams(-1,0,1)); setContentView(root);
        collect.requestFocus(); collect.setOnClickListener(v -> { collect.setEnabled(false); save.setEnabled(false); new Thread(() -> { try {report=collectReport().toString(2);} catch(Exception e) {report=""; runOnUiThread(() -> output.setText(e.toString()));} runOnUiThread(() -> { if(!report.isEmpty()) output.setText(report); collect.setEnabled(true); save.setEnabled(!report.isEmpty()); }); }).start(); });
        save.setOnClickListener(v -> {Intent i = new Intent(Intent.ACTION_CREATE_DOCUMENT); i.setType("application/json"); i.addCategory(Intent.CATEGORY_OPENABLE); i.putExtra(Intent.EXTRA_TITLE,"devcheck.json"); try {startActivityForResult(i,42);} catch(Exception e) {output.setText("File picker unavailable: "+e+"\n"+report);} });
    }
    private String file(String path) throws Exception {try(BufferedReader r=new BufferedReader(new FileReader(path))){StringBuilder b=new StringBuilder();String l;while((l=r.readLine())!=null&&b.length()<262144)b.append(l).append('\n');return b.toString();}}
    private JSONObject collectReport() throws Exception {
        JSONObject root=new JSONObject();JSONArray a=new JSONArray();root.put("schema",1);root.put("platform","android");root.put("architecture",Build.CPU_ABI);root.put("time",new java.text.SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ssZ",java.util.Locale.US).format(new java.util.Date()));root.put("checks",a);
        a.put(check("system","Build",()->Build.MANUFACTURER+" "+Build.MODEL+"\nAndroid "+Build.VERSION.RELEASE+" API "+Build.VERSION.SDK_INT+"\n"+Build.HARDWARE+"\n"+Build.FINGERPRINT));
        a.put(check("cpu","/proc/cpuinfo",()->file("/proc/cpuinfo")));
        a.put(check("memory","ActivityManager",()->{ActivityManager.MemoryInfo m=new ActivityManager.MemoryInfo();((ActivityManager)getSystemService(ACTIVITY_SERVICE)).getMemoryInfo(m);return "total="+m.totalMem+" available="+m.availMem;}));
        a.put(check("storage","StatFs",()->{StatFs s=new StatFs(getFilesDir().getPath());return "total="+s.getTotalBytes()+" available="+s.getAvailableBytes();}));
        a.put(check("battery","ACTION_BATTERY_CHANGED",()->{Intent i=registerReceiver(null,new IntentFilter(Intent.ACTION_BATTERY_CHANGED));if(i==null)throw new IOException("No battery data");return "level="+i.getIntExtra(BatteryManager.EXTRA_LEVEL,-1)+" scale="+i.getIntExtra(BatteryManager.EXTRA_SCALE,-1)+" temperature_tenths_C="+i.getIntExtra(BatteryManager.EXTRA_TEMPERATURE,-1)+" voltage_mV="+i.getIntExtra(BatteryManager.EXTRA_VOLTAGE,-1);}));
        a.put(check("display","DisplayMetrics",()->{DisplayMetrics m=new DisplayMetrics();getWindowManager().getDefaultDisplay().getRealMetrics(m);return m.widthPixels+"x"+m.heightPixels+" @ "+getWindowManager().getDefaultDisplay().getRefreshRate()+" Hz";}));
        a.put(check("codecs","MediaCodecList",()->{StringBuilder b=new StringBuilder();for(int j=0;j<MediaCodecList.getCodecCount();j++){MediaCodecInfo c=MediaCodecList.getCodecInfoAt(j);b.append(c.getName()).append(c.isEncoder()?" encoder ":" decoder ").append(java.util.Arrays.toString(c.getSupportedTypes())).append('\n');}return b.toString();}));
        a.put(check("widevine","MediaDrm",()->{MediaDrm d=new MediaDrm(UUID.fromString("edef8ba9-79d6-4ace-a3c8-27dcd51d21ed"));try{return d.getPropertyString("securityLevel");}finally{d.release();}}));
        return root;
    }
    @Override protected void onActivityResult(int request,int result,Intent data){super.onActivityResult(request,result,data);if(request==42&&result==RESULT_OK&&data!=null){try(OutputStream s=getContentResolver().openOutputStream(data.getData())){if(s==null)throw new IOException("No stream");s.write(report.getBytes("UTF-8"));Toast.makeText(this,"Saved",Toast.LENGTH_SHORT).show();}catch(Exception e){Toast.makeText(this,e.toString(),Toast.LENGTH_LONG).show();}}}
}
