package com.tvbridge.client;
import java.io.*;
import java.net.*;
import java.nio.charset.StandardCharsets;
import java.security.*;
import java.util.*;
import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;

final class SmartConnect {
 static String hex(byte[] b){StringBuilder s=new StringBuilder();for(byte v:b)s.append(String.format(Locale.ROOT,"%02x",v&255));return s.toString();}
 static String nonce(){byte[] b=new byte[16];new SecureRandom().nextBytes(b);return hex(b);}
 static String proof(String key,String nonce)throws Exception{Mac mac=Mac.getInstance("HmacSHA256");mac.init(new SecretKeySpec(key.getBytes(StandardCharsets.UTF_8),"HmacSHA256"));return hex(mac.doFinal(("TVBRIDGE_ROUTE_V1|"+nonce).getBytes(StandardCharsets.UTF_8)));}
 static boolean verified(String key,String nonce,String response)throws Exception{return response.matches("[0-9a-f]{64}")&&MessageDigest.isEqual(proof(key,nonce).getBytes(StandardCharsets.US_ASCII),response.getBytes(StandardCharsets.US_ASCII));}
 static boolean probeLocal(String base,String key){HttpURLConnection c=null;try{
  String n=nonce();c=(HttpURLConnection)new URL(base+"/route-proof?nonce="+n).openConnection(Proxy.NO_PROXY);c.setInstanceFollowRedirects(false);c.setConnectTimeout(850);c.setReadTimeout(1100);c.setUseCaches(false);
  if(c.getResponseCode()!=200)return false;
  try(InputStream in=c.getInputStream()){byte[] b=new byte[65];int size=0;while(size<b.length){int r=in.read(b,size,b.length-size);if(r<0)break;size+=r;}return size==64&&verified(key,n,new String(b,0,size,StandardCharsets.US_ASCII));}
 }catch(Exception e){return false;}finally{if(c!=null)c.disconnect();}}
 static int retryDelay(int attempt){return Math.min(8000,1000<<Math.max(0,Math.min(3,attempt-1)));}
}
