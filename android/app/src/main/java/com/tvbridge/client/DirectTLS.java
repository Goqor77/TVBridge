package com.tvbridge.client;

import java.io.IOException;
import java.net.*;
import java.security.*;
import java.security.cert.*;
import javax.net.ssl.*;
import java.util.Locale;

/** Private per-PC trust anchor acquired by explicit pairing on a trusted LAN.
 * No global trust override. A changed certificate requires explicit re-pairing. */
final class DirectTLS {
    private final String pin;
    final SSLSocketFactory factory;
    static String base(String value){try{
        if(value==null||!value.matches("https://[A-Za-z0-9.-]+:[0-9]{1,5}"))return null;
        URL u=new URL(value);if(u.getPort()<1||u.getPort()>65535||u.getHost().length()>253)return null;
        for(String label:u.getHost().split("\\.",-1)){if(label.isEmpty()||label.length()>63||label.startsWith("-")||label.endsWith("-"))return null;}
        return "https://"+u.getHost().toLowerCase(Locale.ROOT)+":"+u.getPort();
    }catch(Exception e){return null;}}
    DirectTLS(String pin)throws GeneralSecurityException{
        if(pin==null||!pin.matches("[0-9a-f]{64}"))throw new CertificateException("Invalid PC certificate fingerprint");
        this.pin=pin;
        X509TrustManager tm=new X509TrustManager(){
            public X509Certificate[] getAcceptedIssuers(){return new X509Certificate[0];}
            public void checkClientTrusted(X509Certificate[] chain,String auth)throws CertificateException{throw new CertificateException("Client certificates not supported");}
            public void checkServerTrusted(X509Certificate[] chain,String auth)throws CertificateException{if(chain==null||chain.length==0)throw new CertificateException("Missing PC certificate");check(chain[0]);}
        };
        SSLContext ctx=SSLContext.getInstance("TLS");ctx.init(null,new TrustManager[]{tm},new SecureRandom());factory=ctx.getSocketFactory();
    }
    private void check(java.security.cert.Certificate cert)throws CertificateException{
        if(!(cert instanceof X509Certificate))throw new CertificateException("Not an X.509 certificate");
        X509Certificate x=(X509Certificate)cert;x.checkValidity();
        try{String actual=SmartConnect.hex(MessageDigest.getInstance("SHA-256").digest(x.getEncoded()));if(!MessageDigest.isEqual(pin.getBytes(java.nio.charset.StandardCharsets.US_ASCII),actual.getBytes(java.nio.charset.StandardCharsets.US_ASCII)))throw new CertificateException("PC certificate changed; pair again on LAN");}catch(NoSuchAlgorithmException e){throw new CertificateException(e);}
    }
    HttpsURLConnection connection(URL u)throws IOException{
        if(!"https".equals(u.getProtocol()))throw new IOException("TLS required");
        HttpsURLConnection c=(HttpsURLConnection)u.openConnection(Proxy.NO_PROXY);c.setSSLSocketFactory(factory);
        // Identity is the exact, explicitly paired certificate, not a public DNS name.
        c.setHostnameVerifier((host,session)->{try{check(session.getPeerCertificates()[0]);return true;}catch(Exception e){return false;}});
        c.setInstanceFollowRedirects(false);return c;
    }
    Socket socket(URL u)throws IOException{
        Socket plain=new Socket();try{plain.setTcpNoDelay(true);plain.connect(new InetSocketAddress(u.getHost(),u.getPort()),1500);plain.setSoTimeout(2500);
            SSLSocket tls=(SSLSocket)factory.createSocket(plain,u.getHost(),u.getPort(),true);
            java.util.ArrayList<String> protocols=new java.util.ArrayList<>();for(String p:tls.getSupportedProtocols())if(p.equals("TLSv1.2")||p.equals("TLSv1.3"))protocols.add(p);
            tls.setEnabledProtocols(protocols.toArray(new String[0]));tls.startHandshake();check(tls.getSession().getPeerCertificates()[0]);return tls;
        }catch(Exception e){try{plain.close();}catch(IOException ignored){}throw new IOException("Direct TLS handshake failed",e);}
    }
    boolean probe(String base,String key){HttpsURLConnection c=null;try{c=connection(new URL(base+"/ping"));c.setConnectTimeout(2200);c.setReadTimeout(3000);c.setRequestProperty("X-TVBridge-Key",key);c.setUseCaches(false);if(c.getResponseCode()!=200)return false;try(java.io.InputStream in=c.getInputStream()){while(in.read()!=-1){}}return true;}catch(Exception e){return false;}finally{if(c!=null)c.disconnect();}}
}
