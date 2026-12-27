import org.hl7.fhir.validation.ValidationEngine;
import org.hl7.fhir.r5.elementmodel.Manager.FhirFormat;
import java.nio.file.*;
import java.util.*;
class Direct {
 public static void main(String[] args)throws Exception{
 long t=System.nanoTime();
 var e=new ValidationEngine.ValidationEngineBuilder().withVersion("4.0.1").withNoTerminologyServer().withThoVersion("7.0.1").withExtensionsVersion("5.2.0").fromSource("hl7.fhir.r4.core#4.0.1");
 e.setAllowExampleUrls(true); e.prepare();
 System.out.println("build ms "+(System.nanoTime()-t)/1e6);
 var validator=e.getValidator(FhirFormat.JSON); for(String s:args){
 byte[] b=Files.readAllBytes(Path.of("cases/"+s+".json"));
 int n=s.equals("many")?100:200;
 long[] a=new long[n];
 for(int i=-n/2;i<n;i++){
 t=System.nanoTime();
 var r=new ArrayList<org.hl7.fhir.utilities.validation.ValidationMessage>(); validator.validate(null,r,new java.io.ByteArrayInputStream(b),FhirFormat.JSON);
 if(i>=0)a[i]=System.nanoTime()-t;
 if(r.stream().anyMatch(x->x.getLevel().isError())) throw new IllegalStateException(r.toString());
 if(i==0){System.out.println("result "+s+" "+r.size());r.stream().limit(6).forEach(x->System.out.println(x.getLevel()+" "+x.getLocation()+" "+x.getMessage()));}
 }
 Arrays.sort(a);System.out.printf("time %s %d %d %d%n",s,a[n/2],a[n*95/100],a[n*99/100]);
 }
 }}
