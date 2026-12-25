package com.tvbridge.client;
public class SmartConnectCheck {
 public static void main(String[] args)throws Exception{
  String key="0123456789abcdef0123456789abcdef", nonce="fedcba9876543210fedcba9876543210";
  String expected=args[0];if(!SmartConnect.verified(key,nonce,expected)||SmartConnect.verified(key,SmartConnect.nonce(),expected)||SmartConnect.verified("ffffffffffffffffffffffffffffffff",nonce,expected))throw new AssertionError("proof");
  for(int i=1;i<=5;i++)if(SmartConnect.retryDelay(i)!=Math.min(8000,1000<<(i-1)))throw new AssertionError("delay");
  if(args.length>1&&(!SmartConnect.probeLocal(args[1],key)||SmartConnect.probeLocal(args[1],"ffffffffffffffffffffffffffffffff")))throw new AssertionError("HTTP proof");
  System.out.println("SmartConnect proof and backoff OK");
 }
}
