package com.tvbridge.client;

/** Conservative client-side rate selection. One observation per ~1s of video.
 * Gaps are unrecovered frame/sequence discontinuities, not a packet-loss percentage.
 * This controller never changes resolution or codec, and never exceeds the chosen ceiling. */
final class SmartBitrate {
    private static final int[] RATES={5,10,20,35,60,90};
    private final int ceiling;
    private long baseline=-1, lastChange, badSince=-1, goodSince=-1;
    SmartBitrate(int ceiling,long now){this.ceiling=ceiling;lastChange=now-12000;}
    void pause(){badSince=goodSince=-1;}
    void restarted(long now){lastChange=now;pause();}
    int observe(long now,int rate,int targetFps,double fps,long rtt,long gaps,boolean allowed){
        if(!allowed){pause();return rate;}
        if(rtt>=0&&(baseline<0||rtt<baseline))baseline=rtt;
        boolean slow=rtt>=0&&baseline>=0&&rtt>=baseline+25&&rtt>=baseline*1.8;
        boolean stalled=fps<targetFps*.80;
        boolean bad=gaps>0||(slow&&stalled)|| (rtt>=0&&baseline>=0&&rtt>=baseline+100);
        boolean good=gaps==0&&!slow&&rtt>=0&&fps>=targetFps*.95;
        if(bad){if(badSince<0)badSince=now;goodSince=-1;}
        else if(good){if(goodSince<0)goodSince=now;badSince=-1;}
        else pause();
        if(now-lastChange<12000)return rate;
        if(badSince>=0&&now-badSince>=3000){int n=rate;for(int r:RATES)if(r<rate)n=r; if(n!=rate){restarted(now);return n;}}
        if(goodSince>=0&&now-goodSince>=30000){for(int r:RATES)if(r>rate&&r<=ceiling){restarted(now);return r;}}
        return rate;
    }
}
