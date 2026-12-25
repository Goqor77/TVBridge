package com.tvbridge.client;

import android.media.*;
import java.io.*;
import java.nio.ByteBuffer;
import java.util.concurrent.*;
import java.util.function.BooleanSupplier;

/** The socket/decoder never waits on a slow audio device. Old PCM is discarded
 * only if playback falls behind. These are local audio queue metrics, not A/V sync. */
final class AudioEngine implements AutoCloseable {
    private static final class Chunk { final byte[] data; final long at=System.nanoTime(); Chunk(byte[] b){data=b;} }
    private final ArrayBlockingQueue<Chunk> queue;
    private final AudioTrack track;
    private final Thread player;
    private final BooleanSupplier live;
    private final java.util.function.IntSupplier volume;
    private final long maxAge;
    private volatile boolean running=true;
    private volatile IOException error;
    final java.util.concurrent.atomic.AtomicLong dropped=new java.util.concurrent.atomic.AtomicLong();
    volatile int underruns;
    AudioEngine(int rate,int ch,boolean stable,BooleanSupplier live,java.util.function.IntSupplier volume)throws IOException {
        this.live=live;this.volume=volume;queue=new ArrayBlockingQueue<>(stable?12:6);maxAge=(stable?160:80)*1000000L;
        int mask=ch==1?AudioFormat.CHANNEL_OUT_MONO:AudioFormat.CHANNEL_OUT_STEREO;
        if(rate<8000||rate>192000||(ch!=1&&ch!=2))throw new IOException("Audio format");
        int min=AudioTrack.getMinBufferSize(rate,mask,AudioFormat.ENCODING_PCM_16BIT);if(min<=0)throw new IOException("Audio format unsupported");
        int frames=Math.max((min+ch*2-1)/(ch*2),rate*(stable?50:20)/1000);
        AudioTrack t=null;
        try{t=create(rate,ch,mask,frames,!stable);if(t.getState()!=AudioTrack.STATE_INITIALIZED)throw new IllegalStateException("AudioTrack init");}
        catch(Exception e){if(t!=null)t.release();t=create(rate,ch,mask,Math.max(frames,rate/20),false);}
        if(t.getState()!=AudioTrack.STATE_INITIALIZED){t.release();throw new IOException("AudioTrack unavailable");}
        track=t;player=new Thread(this::play,"audio-output");player.setDaemon(true);player.start();
    }
    private static AudioTrack create(int rate,int ch,int mask,int frames,boolean fast){
        AudioTrack.Builder b=new AudioTrack.Builder().setAudioAttributes(new AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_GAME).setContentType(AudioAttributes.CONTENT_TYPE_MUSIC).build()).setAudioFormat(new AudioFormat.Builder().setSampleRate(rate).setChannelMask(mask).setEncoding(AudioFormat.ENCODING_PCM_16BIT).build()).setBufferSizeInBytes(frames*ch*2).setTransferMode(AudioTrack.MODE_STREAM);
        if(fast)b.setPerformanceMode(AudioTrack.PERFORMANCE_MODE_LOW_LATENCY);return b.build();
    }
    private void play(){try{
        android.os.Process.setThreadPriority(android.os.Process.THREAD_PRIORITY_AUDIO);track.setVolume(ControlOptions.volume(volume.getAsInt())/100f);track.play();int previous=-1;
        while(running&&live.getAsBoolean()){
            int gain=ControlOptions.volume(volume.getAsInt());if(gain!=previous){track.setVolume(gain/100f);previous=gain;}Chunk c=queue.poll(50,TimeUnit.MILLISECONDS);if(c==null)continue;
            if(System.nanoTime()-c.at>maxAge){dropped.incrementAndGet();continue;}
            int off=0;while(running&&live.getAsBoolean()&&off<c.data.length){int n=track.write(c.data,off,c.data.length-off,AudioTrack.WRITE_BLOCKING);if(n<=0)throw new IOException("AudioTrack write "+n);off+=n;}
            underruns=track.getUnderrunCount();
        }
    }catch(InterruptedException ignored){}catch(Exception e){error=new IOException("Audio output",e);}finally{running=false;try{track.pause();track.flush();}catch(Exception ignored){}track.release();}}
    void offer(byte[] p)throws IOException{if(error!=null)throw error;if(!running)throw new IOException("Audio output stopped");Chunk c=new Chunk(p);if(!queue.offer(c)){if(queue.poll()!=null)dropped.incrementAndGet();queue.offer(c);}}
    @Override public void close(){running=false;player.interrupt();try{player.join(1000);}catch(InterruptedException e){Thread.currentThread().interrupt();}queue.clear();}
    static MediaCodec opus(byte[] head)throws IOException{
        MediaCodec d=MediaCodec.createDecoderByType("audio/opus");
        try{MediaFormat f=MediaFormat.createAudioFormat("audio/opus",48000,2);f.setByteBuffer("csd-0",ByteBuffer.wrap(head));f.setByteBuffer("csd-1",AudioPackets.ns(AudioPackets.preSkipNs(head)));f.setByteBuffer("csd-2",AudioPackets.ns(80000000));f.setInteger(MediaFormat.KEY_PCM_ENCODING,AudioFormat.ENCODING_PCM_16BIT);f.setInteger(MediaFormat.KEY_MAX_INPUT_SIZE,4096);d.configure(f,null,null,0);d.start();return d;}catch(Exception e){d.release();throw new IOException("Opus decoder unavailable",e);}
    }
    static void drain(MediaCodec d,AudioEngine sink,long wait)throws IOException{
        MediaCodec.BufferInfo info=new MediaCodec.BufferInfo();
        for(;;){int i=d.dequeueOutputBuffer(info,wait);wait=0;if(i==MediaCodec.INFO_TRY_AGAIN_LATER)return;
            if(i==MediaCodec.INFO_OUTPUT_FORMAT_CHANGED){MediaFormat f=d.getOutputFormat();if(f.getInteger(MediaFormat.KEY_SAMPLE_RATE)!=48000||f.getInteger(MediaFormat.KEY_CHANNEL_COUNT)!=2||(f.containsKey(MediaFormat.KEY_PCM_ENCODING)&&f.getInteger(MediaFormat.KEY_PCM_ENCODING)!=AudioFormat.ENCODING_PCM_16BIT))throw new IOException("Unsupported Opus output");continue;}
            if(i<0)continue;try{if(info.size>0&&(info.flags&MediaCodec.BUFFER_FLAG_CODEC_CONFIG)==0){ByteBuffer b=d.getOutputBuffer(i);if(b==null||info.size>48000*4)throw new IOException("Invalid Opus output");byte[] p=new byte[info.size];b.position(info.offset);b.limit(info.offset+info.size);b.get(p);sink.offer(p);}}finally{d.releaseOutputBuffer(i,false);}
        }
    }
}
