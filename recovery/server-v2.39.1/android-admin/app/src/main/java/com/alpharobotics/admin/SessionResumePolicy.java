package com.alpharobotics.admin;
/** A saved grant permits server validation, never an unverified local unlock. */
final class SessionResumePolicy {
 static boolean saved(boolean signedOut,String grant,String secret){return !signedOut&&grant!=null&&!grant.isEmpty()&&secret!=null&&!secret.isEmpty();}
 static boolean start(boolean foreground,boolean open,boolean busy,boolean waiting,boolean signedOut,String grant,String secret){return foreground&&!open&&!busy&&waiting&&saved(signedOut,grant,secret);}
 static boolean reusable(boolean persistent,String expected,String actual,String hint,String serverCSRF){
  // The owner account has an empty ID. Missing IDs must not be treated as owner.
  return persistent && LoginPolicy.sameAccount(expected,actual) && hint!=null &&
      hint.matches("[A-Za-z0-9_-]{43}") && hint.equals(serverCSRF);
 }
 static boolean canProbe(boolean signedOut,String previous,String endpoint,String cookie){
  return !signedOut && endpoint!=null && endpoint.equals(previous) &&
      UrlPolicy.tunnel(endpoint)!=null && cookie!=null && !cookie.isEmpty();
 }
}
