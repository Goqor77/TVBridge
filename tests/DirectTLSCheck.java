package com.tvbridge.client;
import java.net.URL;
import java.util.concurrent.atomic.AtomicInteger;
public final class DirectTLSCheck {
 public static void main(String[] args)throws Exception {
  String base=args[0],pin=args[1],key=args[2];DirectTLS correct=new DirectTLS(pin);
  if(!correct.probe(base,key))throw new AssertionError("valid pin failed");
  if(correct.probe(base,"ffffffffffffffffffffffffffffffff"))throw new AssertionError("wrong key accepted");
  String bad=(pin.startsWith("0")?"1":"0")+pin.substring(1);
  if(new DirectTLS(bad).probe(base,key))throw new AssertionError("wrong pin accepted");
  try{new DirectTLS(bad).socket(new URL(base));throw new AssertionError("raw TLS wrong pin accepted");}catch(java.io.IOException expected){}
  InstantInput input=InstantInput.open(new URL(base),key,x->{},correct);
  input.send("{\"type\":\"click\",\"key\":1,\"down\":true}");input.send("{\"type\":\"release\"}");Thread.sleep(150);input.close();
  if(DirectTLS.base("https://a.example:48100") == null||DirectTLS.base("https://a.example:0")!=null||DirectTLS.base("https://a.example:48100/r/x")!=null)throw new AssertionError("base validation");
  System.out.println("Direct TLS HTTPS, pin, wrong key, Instant Input OK");
 }
}
