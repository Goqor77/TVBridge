package com.tvbridge.client;
import java.net.URL;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;
public class InstantCheck {
 public static void main(String[] args) throws Exception {
  CountDownLatch padError = new CountDownLatch(1);
  try (InstantInput c=InstantInput.open(new URL(args[0]),args[1],a->{if(a==1)padError.countDown();})) {
   c.send("{\"type\":\"click\",\"key\":1,\"down\":true}");
   c.send("{\"type\":\"click\",\"key\":1,\"down\":false}");
   c.send("{\"type\":\"pad\",\"buttons\":4096}");
   if(!padError.await(2,TimeUnit.SECONDS))throw new AssertionError("Missing pad ACK");
   c.send("{\"type\":\"release\"}");
  }
  System.out.println("Java InstantInput -> Go server OK");
 }
}
