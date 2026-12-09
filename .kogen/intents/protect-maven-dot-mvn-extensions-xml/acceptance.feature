Feature: Detect protects a tracked Maven .mvn/extensions.xml
  This feature covers project.Detect for Maven projects: a tracked .mvn/extensions.xml is added last to the Protect list when a root pom.xml is tracked, and only then.

  Scenario: Extensions file alone is protected. Details: the tracked files are pom.xml and .mvn/extensions.xml, and Detect runs
    When protect-maven-dot-mvn-extensions-xml: Detect receives:
      """
      {"Files":{"pom.xml":"<project/>",".mvn/extensions.xml":"<extensions/>"},"Tracked":["pom.xml",".mvn/extensions.xml"]}
      """
    Then protect-maven-dot-mvn-extensions-xml: Check names are exactly:
      """
      ["maven-verify"]
      """
    And protect-maven-dot-mvn-extensions-xml: Protect is exactly:
      """
      [".mvn/extensions.xml"]
      """

  Scenario: All five names keep a fixed order. Details: the tracked files are pom.xml, mvnw, .mvn/wrapper/maven-wrapper.properties, .mvn/maven.config, .mvn/jvm.config and .mvn/extensions.xml, and Detect runs
    When protect-maven-dot-mvn-extensions-xml: Detect receives:
      """
      {"Files":{"pom.xml":"<project/>"},"Tracked":[".mvn/extensions.xml",".mvn/jvm.config",".mvn/maven.config",".mvn/wrapper/maven-wrapper.properties","mvnw","pom.xml"]}
      """
    Then protect-maven-dot-mvn-extensions-xml: Check commands are exactly:
      """
      ["./mvnw -B -ntp verify"]
      """
    And protect-maven-dot-mvn-extensions-xml: Protect is exactly:
      """
      ["mvnw",".mvn/wrapper/maven-wrapper.properties",".mvn/maven.config",".mvn/jvm.config",".mvn/extensions.xml"]
      """

  Scenario: Only present names are protected. Details: the tracked files are pom.xml, .mvn/maven.config and .mvn/extensions.xml, and Detect runs
    When protect-maven-dot-mvn-extensions-xml: Detect receives:
      """
      {"Files":{"pom.xml":"<project/>"},"Tracked":["pom.xml",".mvn/maven.config",".mvn/extensions.xml"]}
      """
    Then protect-maven-dot-mvn-extensions-xml: Check names are exactly:
      """
      ["maven-verify"]
      """
    And protect-maven-dot-mvn-extensions-xml: Protect is exactly:
      """
      [".mvn/maven.config",".mvn/extensions.xml"]
      """

  Scenario: A missing pom.xml disables the protection. Details: the project tracks .mvn/extensions.xml and mvnw but no pom.xml, the extensions text is also in the files map, and Detect runs
    When protect-maven-dot-mvn-extensions-xml: Detect receives:
      """
      {"Files":{".mvn/extensions.xml":"<extensions/>"},"Tracked":[".mvn/extensions.xml","mvnw"]}
      """
    Then protect-maven-dot-mvn-extensions-xml: Check names are exactly:
      """
      []
      """
    And protect-maven-dot-mvn-extensions-xml: Protect is exactly:
      """
      []
      """
