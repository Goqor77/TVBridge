package com.tvbridge.client;
import java.security.*;
import java.security.spec.X509EncodedKeySpec;
import java.security.interfaces.RSAPublicKey;
import java.util.Base64;
import java.net.URI;
import java.io.*;

final class UpdateCrypto {
 static final long LIMIT=512L*1024*1024;
 static boolean https(String s){try{URI u=new URI(s);return "https".equals(u.getScheme())&&u.getHost()!=null&&u.getUserInfo()==null&&u.getFragment()==null;}catch(Exception e){return false;}}
 static byte[] verify(String payload,String signature,String key)throws Exception{
  byte[] p=Base64.getDecoder().decode(payload);PublicKey k=KeyFactory.getInstance("RSA").generatePublic(new X509EncodedKeySpec(Base64.getDecoder().decode(key)));
  if(!(k instanceof RSAPublicKey)||((RSAPublicKey)k).getModulus().bitLength()<2048)throw new SecurityException("Invalid RSA key");
  Signature s=Signature.getInstance("SHA256withRSA");s.initVerify(k);s.update(p);if(!s.verify(Base64.getDecoder().decode(signature)))throw new SecurityException("Invalid release signature");return p;
 }
 static int[] version(String s){String[] p=s.split("\\.",-1);if(p.length!=3)throw new IllegalArgumentException("Invalid version");int[] n=new int[3];for(int i=0;i<3;i++){if(!p[i].matches("0|[1-9][0-9]{0,5}"))throw new IllegalArgumentException("Invalid version");n[i]=Integer.parseInt(p[i]);}return n;}
 static boolean newer(String a,String b){int[] x=version(a),y=version(b);for(int i=0;i<3;i++)if(x[i]!=y[i])return x[i]>y[i];return false;}
 static String hex(byte[] a){StringBuilder s=new StringBuilder();for(byte b:a)s.append(String.format(java.util.Locale.ROOT,"%02x",b&255));return s.toString();}
 static void copyVerified(InputStream in,OutputStream out,long size,String hash)throws Exception{if(size<=0||size>LIMIT||!hash.matches("[0-9a-fA-F]{64}"))throw new IOException("Invalid asset metadata");MessageDigest md=MessageDigest.getInstance("SHA-256");byte[] b=new byte[32768];long count=0;int n;while((n=in.read(b))!=-1){count+=n;if(count>size)throw new IOException("Asset too large");md.update(b,0,n);out.write(b,0,n);}if(count!=size||!hex(md.digest()).equalsIgnoreCase(hash))throw new SecurityException("Asset SHA-256 or size mismatch");}
}
