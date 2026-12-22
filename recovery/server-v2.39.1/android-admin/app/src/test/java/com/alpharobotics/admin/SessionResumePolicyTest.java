package com.alpharobotics.admin;
import org.junit.Test;
import static org.junit.Assert.*;
public class SessionResumePolicyTest {
 @Test public void savedAccountSelectsRestoreInsteadOfLogin(){assertTrue(SessionResumePolicy.saved(false,"grant","secret"));assertFalse(SessionResumePolicy.saved(true,"grant","secret"));assertFalse(SessionResumePolicy.saved(false,"","secret"));assertFalse(SessionResumePolicy.saved(false,"grant",""));}
 @Test public void restartedProcessStillNeedsServerProof(){UnlockPolicy state=new UnlockPolicy();assertTrue(SessionResumePolicy.start(true,state.isOpen(),false,true,false,"grant","secret"));assertFalse(state.isOpen());state.authenticated();assertFalse(SessionResumePolicy.start(true,state.isOpen(),false,true,false,"grant","secret"));}
 @Test public void logoutAndManualLoginCannotBeOverriddenByAutoRestore(){assertFalse(SessionResumePolicy.start(true,false,false,true,true,"grant","secret"));assertFalse(SessionResumePolicy.start(true,false,false,false,false,"grant","secret"));}
 @Test public void backgroundAndInflightRestoreCannotStartDuplicates(){assertFalse(SessionResumePolicy.start(false,false,false,true,false,"grant","secret"));assertFalse(SessionResumePolicy.start(true,false,true,true,false,"grant","secret"));assertTrue(SessionResumePolicy.start(true,false,false,true,false,"grant","secret"));}
 @Test public void sameHostNeedsActiveCookieAndNoLogout(){
  String base="https://unit-example.trycloudflare.com";
  assertTrue(SessionResumePolicy.canProbe(false,base,base,"s=1"));
  assertFalse(SessionResumePolicy.canProbe(true,base,base,"s=1"));
  assertFalse(SessionResumePolicy.canProbe(false,base,base,null));
  assertFalse(SessionResumePolicy.canProbe(false,base,base,""));
  assertFalse(SessionResumePolicy.canProbe(false,base,"https://other.trycloudflare.com","s=1"));
  assertFalse(SessionResumePolicy.canProbe(false,"https://example.com","https://example.com","s=1"));
 }
 @Test public void onlyFreshMatchingDeviceProofResumes(){
  String hint="x".repeat(43);
  assertTrue(SessionResumePolicy.reusable(true,"","",hint,hint));
  assertTrue(SessionResumePolicy.reusable(true,"m","m",hint,hint));
  assertFalse(SessionResumePolicy.reusable(false,"m","m",hint,hint));
  assertFalse(SessionResumePolicy.reusable(true,"m","",hint,hint));
  assertFalse(SessionResumePolicy.reusable(true,"",null,hint,hint));
  assertFalse(SessionResumePolicy.reusable(true,"m","m",hint,"y".repeat(43)));
  assertFalse(SessionResumePolicy.reusable(true,"m","m","",""));
 }
}
