Feature: Detect protects tracked Maven .mvn config files
  This feature covers project.Detect for Maven projects: a tracked .mvn/maven.config or .mvn/jvm.config is added to the Protect list when a root pom.xml is tracked, and only then.

  Scenario: Given a project whose tracked files are pom.xml and .mvn/maven.config, when Detect runs, the Maven check is detected and the Protect list contains .mvn/maven.config
    When protect-maven-dot-mvn-config-files: Detect receives:
      """
      {"Files":{"pom.xml":"<project/>",".mvn/maven.config":"-T 1C\n"},"Tracked":["pom.xml",".mvn/maven.config"]}
      """
    Then protect-maven-dot-mvn-config-files: Check names are exactly:
      """
      ["maven-verify"]
      """
    And protect-maven-dot-mvn-config-files: Protect is exactly:
      """
      [".mvn/maven.config"]
      """

  Scenario: Given a project whose tracked files are pom.xml, mvnw, .mvn/jvm.config and .mvn/wrapper/maven-wrapper.properties, when Detect runs, the wrapper check runs through ./mvnw
    When protect-maven-dot-mvn-config-files: Detect receives:
      """
      {"Files":{"pom.xml":"<project/>"},"Tracked":["pom.xml","mvnw",".mvn/jvm.config",".mvn/wrapper/maven-wrapper.properties"]}
      """
    Then protect-maven-dot-mvn-config-files: Check commands are exactly:
      """
      ["./mvnw -B -ntp verify"]
      """
    And protect-maven-dot-mvn-config-files: Protect is exactly:
      """
      ["mvnw",".mvn/wrapper/maven-wrapper.properties",".mvn/jvm.config"]
      """

  Scenario: Given a project whose tracked files are only pom.xml, when Detect runs, the Maven check is detected without any .mvn protection
    When protect-maven-dot-mvn-config-files: Detect receives:
      """
      {"Files":{"pom.xml":"<project/>"},"Tracked":["pom.xml"]}
      """
    Then protect-maven-dot-mvn-config-files: Check names are exactly:
      """
      ["maven-verify"]
      """
    And protect-maven-dot-mvn-config-files: Protect is exactly:
      """
      []
      """

  Scenario: Given a project with a tracked build.gradle and a tracked .mvn/maven.config but no pom.xml, when Detect runs, only the Gradle check is detected
    When protect-maven-dot-mvn-config-files: Detect receives:
      """
      {"Files":{"build.gradle":"",".mvn/maven.config":"-T 1C\n"},"Tracked":["build.gradle",".mvn/maven.config"]}
      """
    Then protect-maven-dot-mvn-config-files: Check names are exactly:
      """
      ["gradle-check"]
      """
    And protect-maven-dot-mvn-config-files: Protect is exactly:
      """
      []
      """
