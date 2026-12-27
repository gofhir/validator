using System.Diagnostics;
using Firely.Fhir.Validation;
using Hl7.Fhir.Model;
using Hl7.Fhir.Serialization;
using Hl7.Fhir.Specification.Source;
using Hl7.Fhir.Specification.Terminology;
var source = new DirectorySource("jhome/.fhir/packages/hl7.fhir.r4.core#4.0.1/package", new DirectorySourceSettings { Mask = "*.json" });
var resolver = new CachedResolver(source);
var validator = new Validator(resolver,new LocalTerminologyService(resolver));
var parser = new FhirJsonDeserializer();
foreach(var name in args){
 try {
 var data=File.ReadAllBytes("cases/"+name+".json");
 long[] times=new long[200];
 for(int i=-100;i<200;i++){
  long start=Stopwatch.GetTimestamp();
  var resource=parser.Deserialize<Resource>(System.Text.Encoding.UTF8.GetString(data));
  var result=validator.Validate(resource);
  if(i>=0) times[i]=(long)Stopwatch.GetElapsedTime(start).TotalNanoseconds;
  if(!result.Success) throw new Exception("Unexpected rejection "+name);
  if(i==0){
   Console.WriteLine($"result {name} {result.Issue.Count}");
   foreach(var x in result.Issue) Console.WriteLine($"{x.Severity} {string.Join(",",x.Expression)} {x.Details?.Text} {x.Diagnostics}");
  }
 }
 Array.Sort(times);
 Console.WriteLine($"time {name} {times[100]} {times[190]} {times[198]}");
 } catch (DeserializationFailedException ex) { Console.WriteLine($"parse-error {name} {ex.Message}"); }
}
