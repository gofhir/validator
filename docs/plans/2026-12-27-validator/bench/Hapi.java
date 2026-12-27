import ca.uhn.fhir.context.FhirContext;
import ca.uhn.fhir.context.support.DefaultProfileValidationSupport;
import org.hl7.fhir.common.hapi.validation.support.*;
import org.hl7.fhir.common.hapi.validation.validator.FhirInstanceValidator;
import java.nio.file.*;
import java.util.Arrays;
class Hapi {
 public static void main(String[] args) throws Exception {
  var ctx=FhirContext.forR4();
  var chain=new ValidationSupportChain(new DefaultProfileValidationSupport(ctx),
      new CommonCodeSystemsTerminologyService(ctx), new InMemoryTerminologyServerValidationSupport(ctx));
  var module=new FhirInstanceValidator(chain);
  module.setAllowExamples(true);
  var engine=ctx.newValidator().registerValidatorModule(module);
  for(String name:args){
   var bytes=Files.readAllBytes(Path.of("cases/"+name+".json"));
   long[] samples=new long[200];
   for(int i=-100;i<200;i++){
    long start=System.nanoTime();
    var result=engine.validateWithResult(new String(bytes,java.nio.charset.StandardCharsets.UTF_8));
    if(i>=0)samples[i]=System.nanoTime()-start;
    if(!result.isSuccessful()) throw new IllegalStateException(result.toString());
    if(i==0){
     System.out.println("result "+name+" "+result.getMessages().size());
     for(var m:result.getMessages()) System.out.println(m.getSeverity()+" "+m.getLocationString()+" "+m.getMessage());
    }
   }
   Arrays.sort(samples);
   System.out.printf("time %s %d %d %d%n",name,samples[100],samples[190],samples[198]);
  }
 }
}
