package com.tvbridge.client;

import java.io.*;
import java.net.*;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.atomic.AtomicInteger;

/** Persistent, ordered direct TCP input channel. No per-event round-trip wait. */
final class InstantInput implements Closeable {
    private final Socket socket;
    private final InputStream in;
    private final DataOutputStream out;
    private final AtomicInteger pending = new AtomicInteger();
    private volatile boolean closed;
    private InstantInput(Socket s, InputStream i, DataOutputStream o) {socket=s;in=i;out=o;}
    interface Failure { void onAck(int status); }
    static InstantInput open(URL url, String key, Failure listener) throws IOException {
        return open(url,key,listener,null);
    }
    static InstantInput open(URL url, String key, Failure listener, DirectTLS secure) throws IOException {
        if ((!"http".equals(url.getProtocol()) && !("https".equals(url.getProtocol())&&secure!=null)) || !key.matches("[0-9a-f]{32}")) throw new IOException("Direct input only");
        Socket s = secure!=null?secure.socket(url):new Socket();
        try {
            s.setTcpNoDelay(true); if(!s.isConnected())s.connect(new InetSocketAddress(url.getHost(),url.getPort()),800); s.setSoTimeout(1500);
            DataOutputStream out=new DataOutputStream(s.getOutputStream());
            InputStream in=new BufferedInputStream(s.getInputStream());
            String req="GET /input-fast HTTP/1.1\r\nHost: "+url.getHost()+":"+url.getPort()+"\r\nConnection: Upgrade\r\nUpgrade: tvbridge-input-v1\r\nX-TVBridge-Key: "+key+"\r\n\r\n";
            out.write(req.getBytes(StandardCharsets.US_ASCII));out.flush();
            String status=line(in); if (!status.startsWith("HTTP/1.1 101 "))throw new IOException("Input upgrade unavailable");
            boolean upgrade=false; int total=0;String h;
            while (!(h=line(in)).isEmpty()) {total+=h.length();if(total>8192)throw new IOException("Input headers too large");if(h.equalsIgnoreCase("Upgrade: tvbridge-input-v1"))upgrade=true;}
            if(!upgrade)throw new IOException("Incorrect input protocol");
            InstantInput channel=new InstantInput(s,in,out);
            Thread reader=new Thread(()->channel.readAcks(listener),"tvb-input-ack");reader.setDaemon(true);reader.start();return channel;
        } catch(IOException|RuntimeException e){try{s.close();}catch(IOException ignored){}throw e;}
    }
    private static String line(InputStream in) throws IOException {
        ByteArrayOutputStream b=new ByteArrayOutputStream();
        for(int i=0;i<4096;i++){int c=in.read();if(c<0)throw new EOFException();if(c=='\n')return new String(b.toByteArray(),StandardCharsets.US_ASCII).trim();b.write(c);}throw new IOException("Input header too long");
    }
    private void readAcks(Failure listener) {
        try {while(!closed){int a=in.read();if(a<0)throw new EOFException();if(a>2||pending.decrementAndGet()<0)throw new IOException("Invalid input ACK");if(a!=0)listener.onAck(a);}}
        catch(IOException|RuntimeException ignored){}finally{close();}
    }
    boolean alive(){return !closed;}
    // One writer (input executor); ACKs are received on a separate thread.
    void send(String json) throws IOException {
        byte[] b=json.getBytes(StandardCharsets.UTF_8);
        if(closed||b.length==0||b.length>2048)throw new IOException("Input channel closed or invalid event");
        if(pending.incrementAndGet()>64){close();throw new IOException("Input channel congested");}
        try {byte[] packet=new byte[b.length+2];packet[0]=(byte)(b.length>>>8);packet[1]=(byte)b.length;System.arraycopy(b,0,packet,2,b.length);out.write(packet);out.flush();}
        catch(IOException e){close();throw e;}
    }
    public void close(){closed=true;try{socket.close();}catch(IOException ignored){}}
}
