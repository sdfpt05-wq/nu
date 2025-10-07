import json

log_data = """
INFO[0007] Message Content: {"u":"2607f689-6205-4038-b28b-52d9362cd528","t":1755522626,"cnt":0,"ev":"dispense","tag":"cae1d1d5-ac50-4d38-bc87-6e9186a3af08","cuid":"3512624","d_vol":1000,"a_vol":1000,"r_vol":14050.94336,"a":210,"s":0,"dt":56}
INFO[0007] Message Content: {"u":"e0c9a4f4-f486-4063-9fc4-d08110953337","t":1755523124,"cnt":0,"ev":"dispense","tag":"67ec4c66-f339-4025-a44f-2bb23459c4a5","cuid":"3512624","d_vol":40,"a_vol":40,"r_vol":24600.25781,"a":10,"s":0,"dt":3}
INFO[0007] Message Content: {"u":"0a02b5e5-811e-4fab-baf9-0c801f35452d","t":1755523179,"cnt":0,"ev":"dispense","tag":"303a42b3-cc8e-4ca3-931d-4b4c61f2d9a1","cuid":"3512624","d_vol":40,"a_vol":40,"r_vol":25892.80273,"a":10,"s":0,"dt":3}
INFO[0007] Message Content: {"u":"791aa1bf-e32c-4220-8af2-76c9ad34ab30","t":1755526005,"cnt":0,"ev":"dispense","tag":"b2d214a0-41d3-4b30-854d-968af9e57550","cuid":"3612624","d_vol":1000,"a_vol":1000,"r_vol":23505.82422,"a":250,"s":0,"dt":50}
INFO[0007] Message Content: {"u":"b2699d5c-6669-419f-94cf-bf132688d18f","t":1755529262,"cnt":0,"ev":"dispense","tag":"302ef944-bdae-4fd9-80ee-6a67b365fe40","cuid":"3612624","d_vol":500,"a_vol":51.67616653,"r_vol":23126.48047,"a":125,"s":2,"dt":28}
INFO[0007] Message Content: {"u":"8a115fa7-5696-4a28-bbe1-76764c747918","t":1755589876,"cnt":0,"ev":"dispense","tag":"1909ccb3-6e3c-4d00-8ab2-153371c09430","cuid":"3612624","d_vol":1000,"a_vol":1000,"r_vol":22274.40625,"a":250,"s":0,"dt":46}
INFO[0007] Message Content: {"u":"70f579df-96ea-4ae2-b183-b523bd5a8ed6","t":1755611956,"cnt":0,"ev":"dispense","tag":"b0baa17a-6dd4-4ff2-b083-7f500f27088b","cuid":"3612624","d_vol":960,"a_vol":960,"r_vol":21292.92383,"a":240,"s":0,"dt":43}
INFO[0007] Message Content: {"u":"90b9de85-5740-4c00-8463-ce0efafa1710","t":1755683911,"cnt":0,"ev":"dispense","tag":"4361dc48-3917-4420-8662-7c40c2939130","cuid":"3612624","d_vol":40,"a_vol":39.99999619,"r_vol":531166,"a":10,"p":0,"s":0,"dt":4}
INFO[0008] Message Content: {"u":"731b9c02-a9d5-4daa-b81c-dd1aff879844","t":1755687227,"cnt":0,"ev":"dispense","tag":"d1ad49f1-cab1-4eb9-879f-d77fc0ad47e9","cuid":"3612624","d_vol":960,"a_vol":960,"r_vol":530282.4375,"a":240,"p":0,"s":0,"dt":37}
INFO[0008] Message Content: {"u":"487ffaf3-fc0e-4c18-bdf8-345d9611a4f7","t":1755769647,"cnt":0,"ev":"dispense","tag":"2f5f9229-11c5-4a10-85bb-f00a431f4e40","cuid":"3612624","d_vol":1000,"a_vol":1000.000061,"r_vol":528450.625,"a":240,"p":0,"s":0,"dt":44}
INFO[0008] Message Content: {"u":"dc870eae-637e-4577-abf8-489826015470","t":1755770043,"cnt":0,"ev":"dispense","tag":"17b61cb1-da89-4be8-86d0-d21880684c72","cuid":"3612624","d_vol":583.333313,"a_vol":583.333313,"r_vol":527870.4375,"a":140,"p":0,"s":0,"dt":25}
INFO[0008] Message Content: {"u":"890259f3-9260-4336-a268-4807df86bef8","t":1755770160,"cnt":0,"ev":"dispense","tag":"af1eb749-2350-4a7a-95c0-779828af2502","cuid":"3612624","d_vol":500,"a_vol":500.0000305,"r_vol":527361.1875,"a":120,"p":0,"s":0,"dt":22}
INFO[0008] Message Content: {"u":"ccf41392-3713-4620-8888-95ca93a90e20","t":1755786026,"cnt":0,"ev":"dispense","tag":"2dc5e363-9a5c-4728-bff9-0da70131fe18","cuid":"3612624","d_vol":260,"a_vol":260,"r_vol":527118.0625,"a":65,"p":0,"s":0,"dt":12}
INFO[0008] Message Content: {"u":"0d05c921-342c-4600-8504-203aab9e4410","t":1755925165,"cnt":0,"ev":"dispense","tag":"b4df6595-8a8c-4a18-baa9-68c244a90ee7","cuid":"3612624","d_vol":500,"a_vol":488.6867981,"r_vol":526497.9375,"a":125,"p":0,"s":2,"dt":21}
INFO[0008] Message Content: {"u":"52eefc93-4988-4481-a715-bac9fb998e9d","t":1755948666,"cnt":0,"ev":"dispense","tag":"870529d0-8c17-44d3-9aab-15ac2b643a98","cuid":"3612624","d_vol":1000,"a_vol":1000.000061,"r_vol":525665.75,"a":250,"p":0,"s":0,"dt":41}
INFO[0008] Message Content: {"u":"806bd4d4-f717-4d1d-bc04-3916dc2ab85e","t":1755957997,"cnt":0,"ev":"dispense","tag":"a3a02706-dec9-40c4-ba6e-bcf8833edcec","cuid":"3612624","d_vol":1000,"a_vol":1000.000061,"r_vol":524666.5,"a":250,"p":0,"s":0,"dt":40}
INFO[0008] Message Content: {"u":"7c142a77-4d22-46f3-89a7-3ea00424d15f","t":1755962436,"cnt":0,"ev":"dispense","tag":"309783d1-c97f-46f8-b6fc-078eece32cc3","cuid":"3612624","d_vol":260,"a_vol":0.034875154,"r_vol":524212.0313,"a":65,"p":0,"s":2,"dt":17}
INFO[0008] Message Content: {"u":"7cad590f-c3ea-4665-a5b4-2bb0a9151c5a","t":1755965205,"cnt":0,"ev":"dispense","tag":"848d3cf3-83cc-4209-8a9e-f788222ee6fb","cuid":"3612624","d_vol":240,"a_vol":-0.367530495,"r_vol":523800.4063,"a":60,"p":0,"s":2,"dt":16}
INFO[0008] Message Content: {"u":"7cad590f-c3ea-4665-a5b4-2bb0a9151c5a","t":1755965205,"cnt":1,"ev":"dispense","tag":"848d3cf3-83cc-4209-8a9e-f788222ee6fb","cuid":"3612624","d_vol":240,"a_vol":-0.367530495,"r_vol":523800.4063,"a":60,"p":0,"s":2,"dt":16}
INFO[0008] Message Content: {"u":"d16910d7-5c65-420b-b5c1-8082a4f83e57","t":1755966384,"cnt":0,"ev":"dispense","tag":"a3d797b3-4fc4-49a3-ac6c-b51958baab46","cuid":"3612624","d_vol":960,"a_vol":960,"r_vol":522817.7188,"a":240,"p":0,"s":0,"dt":39}
INFO[0008] Message Content: {"u":"45aae243-9bb7-4740-85d9-3324c94cbadf","t":1755967883,"cnt":0,"ev":"dispense","tag":"68772570-e556-4326-b0bb-c4262f41b0fd","cuid":"3612624","d_vol":1000,"a_vol":944.7197266,"r_vol":521850.75,"a":250,"p":0,"s":2,"dt":36}
INFO[0008] Message Content: {"u":"307f29e5-3600-4e20-8101-70e249df8550","t":1756008683,"cnt":0,"ev":"dispense","tag":"8760326b-8d23-4928-bdd6-6e6af6647508","cuid":"3612624","d_vol":1000,"a_vol":1000.000061,"r_vol":520763.9375,"a":250,"p":0,"s":0,"dt":41}
INFO[0008] Message Content: {"u":"b65c83be-2e48-46d1-bbaf-9617be3cfdac","t":1756008832,"cnt":0,"ev":"dispense","tag":"916e68f6-1b93-416c-af9f-43dc87e27653","cuid":"3612624","d_vol":260,"a_vol":260,"r_vol":520514.5,"a":65,"p":0,"s":0,"dt":12}
INFO[0008] Message Content: {"u":"587e6527-2c36-4b74-94eb-feae8171f5a4","t":1756025307,"cnt":0,"ev":"dispense","tag":"f5698127-bb94-4cff-b81b-dcd3459d4978","cuid":"3612624","d_vol":1000,"a_vol":1000.000061,"r_vol":519741.8438,"a":250,"p":0,"s":0,"dt":41}
INFO[0008] Message Content: {"u":"02ee94e4-0b22-4e78-85f9-9de114f26d40","t":1756032413,"cnt":0,"ev":"dispense","tag":"270fd9f1-caa2-417c-a919-56dd1dbc430c","cuid":"3612624","d_vol":240,"a_vol":240,"r_vol":519535.8438,"a":60,"p":0,"s":0,"dt":9}
INFO[0008] Message Content: {"u":"65c62a3a-2af2-458c-ae24-08c6e5254676","t":1756032431,"cnt":0,"ev":"dispense","tag":"31801bd4-691e-4ff2-bfe9-0be4ca28ca53","cuid":"3612624","d_vol":20,"a_vol":0.032192454,"r_vol":519260.6875,"a":5,"p":0,"s":2,"dt":20}
INFO[0008] Message Content: {"u":"b291ad66-44f5-4ce9-a3c8-421264b093f0","t":1756034439,"cnt":0,"ev":"dispense","tag":"92cfc839-1c2e-4a57-9a62-e2767ba0836f","cuid":"3612624","d_vol":260,"a_vol":260,"r_vol":519002.5,"a":65,"p":0,"s":0,"dt":12}
INFO[0008] Message Content: {"u":"e82c3517-09c4-4d1b-ab96-5aae254230c1","t":1756044009,"cnt":0,"ev":"dispense","tag":"23977096-4d90-4d8b-8bbf-1490c162080a","cuid":"3612624","d_vol":1000,"a_vol":1000.000061,"r_vol":517891.9688,"a":250,"p":0,"s":0,"dt":40}
INFO[0008] Message Content: {"u":"bb0d0265-aa0d-48bf-9783-8b7daf0fdbf0","t":1756045594,"cnt":0,"ev":"dispense","tag":"be8a637b-01e0-48b8-9803-4ca0245e666b","cuid":"3612624","d_vol":260,"a_vol":260,"r_vol":517622.5,"a":65,"p":0,"s":0,"dt":12}
INFO[0008] Message Content: {"u":"21dc94e3-e15c-4d10-836d-7bf8459b0b50","t":1756212375,"cnt":0,"ev":"dispense","tag":"224d39b9-0016-4810-8dc8-86e1577c1640","cuid":"0000000","d_vol":1000,"a_vol":1000.000061,"r_vol":534849.5625,"a":250,"p":0,"s":0,"dt":40}
INFO[0008] Message Content: {"u":"dffd7635-dd65-4a28-b3bc-b41904f75fe7","t":1756212644,"cnt":0,"ev":"dispense","tag":"356809fe-f857-4538-b873-b83c06d57818","cuid":"0000000","d_vol":1000,"a_vol":1000.000061,"r_vol":533830.3125,"a":250,"p":0,"s":0,"dt":40}
INFO[0008] Message Content: {"u":"85156999-93cb-4d30-8225-53ed72f71070","t":1756220240,"cnt":0,"ev":"dispense","tag":"8802ab70-18b4-4930-8499-991524dfb340","cuid":"3511624","d_vol":1000,"a_vol":1000.000061,"r_vol":22661.79492,"a":250,"p":0,"s":0,"dt":40}
INFO[0008] Message Content: {"u":"7fc7eb9e-47e0-43ec-95fe-8d7a8b1e189d","t":1756224526,"cnt":0,"ev":"dispense","tag":"5c577e31-b303-4e60-8148-43bee0493f00","cuid":"3511624","d_vol":500,"a_vol":500.0000305,"r_vol":22149.00391,"a":125,"p":0,"s":0,"dt":21}
INFO[0008] Message Content: {"u":"95bf565a-e7c6-4e30-8650-22c7f7e2a640","t":1756299993,"cnt":0,"ev":"dispense","tag":"65cc284f-cfc4-4d00-832c-c59ac14ffc20","cuid":"3511624","d_vol":720,"a_vol":720,"r_vol":21469.20117,"a":180,"p":0,"s":0,"dt":29}
INFO[0008] Message Content: {"u":"52cd6f0a-fde6-4b38-b308-59a8687be018","t":1756302468,"cnt":0,"ev":"dispense","tag":"4ab90b94-8c2f-4608-bf04-7ccc2d33a3d7","cuid":"3511624","d_vol":1000,"a_vol":1000.000061,"r_vol":20448.88867,"a":250,"p":0,"s":0,"dt":39}
INFO[0008] Message Content: {"u":"6a49d612-97c5-46ef-adcb-8c5f5729f180","t":1756310908,"cnt":0,"ev":"dispense","tag":"7a307654-8bdf-47e3-a86e-0648083c5ba6","cuid":"3511624","d_vol":500,"a_vol":500.0000305,"r_vol":19865.07617,"a":125,"p":0,"s":0,"dt":21}
"""

total_a = 0
for line in log_data.strip().split('\n'):
    if "Message Content" in line:
        # Split the line to get the JSON part
        json_str = line.split("Message Content: ")[1]
        
        # Load the JSON string into a Python dictionary
        data = json.loads(json_str)
        
        # Check if the key 'a' exists and add its value to the total
        if "a" in data:
            total_a += data["d_vol"]

print(f"The final sum of all 'a' values is: {total_a}")